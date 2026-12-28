package financeiro

import (
	"net/http"
	"slices"
	"sync"
	"testing"
)

const duasDe1000 = `{"contatoId":"CONTATO","descricao":"Aposentadoria","valorTotalCentavos":200000,"forma":"parcelado","parcelas":2,"primeiroVencimento":"2027-01-10"}`

func (m mesa) mudar(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := m.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (m mesa) confirmar(t *testing.T, id, corpo string) (int, map[string]any) {
	t.Helper()
	return m.pedir(t, "a", http.MethodPost, "/v1/comprovantes/"+id+"/confirmar", corpo)
}

func (m mesa) pagas(t *testing.T, escritorio string) int {
	t.Helper()
	return m.contar(t, `SELECT count(*) FROM parcelas_honorario WHERE tenant_id = $1 AND situacao = 'paga'`, m.tenant[escritorio])
}

func duvida(d map[string]any, qual string) bool {
	lista, _ := d["duvidas"].([]any)
	return slices.Contains(lista, any(qual))
}

// Item 26: valor diferente (ou ilegível) não baixa sem a pessoa dizer que viu, nem pela sugestão nem pela escolhida.
func TestComprovante_ValorDiferenteExigeEscolha(t *testing.T) {
	m := novaMesa(t)
	p := parcelas(m.novo(t, "a", duasDe1000))[0]["id"].(string)
	id := m.comprovante(t, "a", 50000)
	for _, corpo := range []string{"", `{"parcelaId":"` + p + `"}`, `{"parcelaId":"` + p + `","ciente":["pagamento_repetido"]}`} {
		st, d := m.confirmar(t, id, corpo)
		if st != http.StatusConflict || !duvida(d, "valor_diferente") || d["parcelaId"] != p ||
			d["valorComprovanteCentavos"] != 50000.0 || d["valorParcelaCentavos"] != 100000.0 {
			t.Fatalf("confirmar %s = %d %v, quero 409 com os dois valores", corpo, st, d)
		}
	}
	m.mudar(t, `UPDATE comprovantes SET valor_centavos = NULL WHERE id = $1`, id)
	if st, d := m.confirmar(t, id, ""); st != http.StatusConflict || !duvida(d, "valor_diferente") || d["valorComprovanteCentavos"] != nil {
		t.Fatalf("ilegível = %d %v, quero 409", st, d)
	}
	if m.pagas(t, "a") != 0 || len(m.aConfirmar(t, "a")) != 1 {
		t.Fatal("o 409 baixou ou decidiu")
	}
	if st, d := m.confirmar(t, id, `{"parcelaId":"`+p+`","ciente":["valor_diferente"]}`); st != http.StatusOK || d["parcelaId"] != p {
		t.Errorf("mesmo assim = %d %v, quero 200 na parcela", st, d)
	}
}

// Item 26: avulso é escolha da pessoa mesmo com parcela em aberto; junto com uma parcela é 400.
func TestComprovante_AvulsoComParcelaAberta(t *testing.T) {
	m := novaMesa(t)
	p := parcelas(m.novo(t, "a", duasDe1000))[0]["id"].(string)
	id := m.comprovante(t, "a", 100000)
	if st, _ := m.confirmar(t, id, `{"avulso":true,"parcelaId":"`+p+`"}`); st != http.StatusBadRequest {
		t.Errorf("avulso com parcela = %d, quero 400", st)
	}
	if st, d := m.confirmar(t, id, `{"avulso":true}`); st != http.StatusOK || d["parcelaId"] != nil || m.pagas(t, "a") != 0 {
		t.Errorf("avulso = %d %v, pagas %d; quero 200 sem baixa", st, d, m.pagas(t, "a"))
	}
}

// Item 26a: o mesmo pagamento não baixa a segunda parcela sem a pessoa ver qual o outro comprovante baixou.
func TestComprovante_PagamentoRepetidoAvisa(t *testing.T) {
	m := novaMesa(t)
	ps := parcelas(m.novo(t, "a", duasDe1000))
	primeiro, segundo := m.comprovante(t, "a", 100000), m.comprovante(t, "a", 100000)
	if st, d := m.confirmar(t, primeiro, ""); st != http.StatusOK || d["parcelaId"] != ps[0]["id"] {
		t.Fatalf("primeiro = %d %v", st, d)
	}
	rep, _ := m.aConfirmar(t, "a")[0].(map[string]any)["repetido"].(map[string]any)
	if rep == nil || rep["comprovanteId"] != primeiro || rep["parcela"].(map[string]any)["parcelaId"] != ps[0]["id"] {
		t.Fatalf("a lista não avisa a parcela do outro comprovante: %v", rep)
	}
	for _, corpo := range []string{"", `{"parcelaId":"` + ps[1]["id"].(string) + `"}`, `{"avulso":true}`} {
		if st, d := m.confirmar(t, segundo, corpo); st != http.StatusConflict || !duvida(d, "pagamento_repetido") || d["repetido"] == nil {
			t.Fatalf("repetido %s = %d %v, quero 409", corpo, st, d)
		}
	}
	if m.pagas(t, "a") != 1 {
		t.Fatalf("pagas = %d, quero 1", m.pagas(t, "a"))
	}
	if st, d := m.confirmar(t, segundo, `{"ciente":["pagamento_repetido"]}`); st != http.StatusOK || d["parcelaId"] != ps[1]["id"] {
		t.Errorf("dois pagamentos de verdade = %d %v, quero 200 na segunda", st, d)
	}
}

// Item 26a: o que conta como o mesmo pagamento, comparado com um confirmado de R$ 1.000,00 em 30/10/2026.
func TestComprovante_CriterioDoRepetido(t *testing.T) {
	m := novaMesa(t)
	outro := m.inserir(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5511999990001', 'João') RETURNING id`, m.tenant["a"])
	confirmado := m.comprovante(t, "a", 100000)
	m.mudar(t, `UPDATE comprovantes SET pagador = 'Maria Souza', recebido_em = '2026-10-31T12:00:00Z' WHERE id = $1`, confirmado)
	m.imagem(t, confirmado, "aaa")
	if st, d := m.confirmar(t, confirmado, ""); st != http.StatusOK {
		t.Fatalf("confirmar = %d %v", st, d)
	}
	for nome, caso := range map[string]struct {
		muda     string
		imagem   string
		repetido bool
	}{
		"mesmo valor e data":             {`situacao = 'novo'`, "bbb", true},
		"outra data":                     {`pago_em = '2026-11-30'`, "bbb", false},
		"outro valor":                    {`valor_centavos = 90000`, "bbb", false},
		"sem data":                       {`pago_em = NULL`, "bbb", true},
		"sem valor":                      {`valor_centavos = NULL`, "bbb", true},
		"mesmo arquivo lido diferente":   {`pago_em = '2026-10-03', valor_centavos = 90000`, "aaa", true},
		"outro contato, mesmo pagador":   {`pagador = 'MARIA SOUZA', contato_id = '` + outro.String() + `'`, "bbb", true},
		"outro contato, pagador diverso": {`pagador = 'João Lima', contato_id = '` + outro.String() + `'`, "bbb", false},
	} {
		id := m.comprovante(t, "a", 100000)
		m.imagem(t, id, caso.imagem)
		m.mudar(t, `UPDATE comprovantes SET `+caso.muda+` WHERE id = $1`, id)
		if got := m.aConfirmar(t, "a")[0].(map[string]any)["repetido"] != nil; got != caso.repetido {
			t.Errorf("%s: repetido = %v, quero %v", nome, got, caso.repetido)
		}
		m.pedir(t, "a", http.MethodPost, "/v1/comprovantes/"+id+"/descartar", "")
	}
	// sem data no confirmado, o pagamento feito depois de ele chegar é outro
	m.mudar(t, `UPDATE comprovantes SET pago_em = NULL WHERE id = $1`, confirmado)
	id := m.comprovante(t, "a", 100000)
	m.mudar(t, `UPDATE comprovantes SET pago_em = '2026-11-30' WHERE id = $1`, id)
	if m.aConfirmar(t, "a")[0].(map[string]any)["repetido"] != nil {
		t.Error("pagamento de novembro acusado de repetir o que chegou em outubro")
	}
}

// imagem liga ao comprovante um arquivo com esse sha256.
func (m mesa) imagem(t *testing.T, comprovante, sha string) {
	t.Helper()
	m.inserir(t, `WITH md AS (INSERT INTO midias (tenant_id, mensagem_id, mime, tamanho, sha256, estado)
			SELECT tenant_id, mensagem_id, 'image/png', 8, $2, 'disponivel' FROM comprovantes WHERE id = $1 RETURNING id)
		UPDATE comprovantes SET midia_id = md.id FROM md WHERE comprovantes.id = $1 RETURNING comprovantes.id`, comprovante, sha)
}

// Item 26a: duas confirmações do mesmo pagamento ao mesmo tempo baixam uma parcela só.
func TestComprovante_DuasConfirmacoesJuntas(t *testing.T) {
	m := novaMesa(t)
	m.novo(t, "a", duasDe1000)
	ps := parcelas(m.novo(t, "a", duasDe1000))
	ids := []string{m.comprovante(t, "a", 100000), m.comprovante(t, "a", 100000)}
	status := make([]int, len(ids))
	var juntas sync.WaitGroup
	for i, id := range ids {
		juntas.Go(func() { status[i], _ = m.confirmar(t, id, `{"parcelaId":"`+ps[i]["id"].(string)+`"}`) })
	}
	juntas.Wait()
	slices.Sort(status)
	if !slices.Equal(status, []int{http.StatusOK, http.StatusConflict}) || m.pagas(t, "a") != 1 {
		t.Errorf("juntas = %v, pagas %d; quero um 200, um 409 e 1 paga", status, m.pagas(t, "a"))
	}
}

// Decisão 3 da spec: a baixa cai no dia do comprovante em São Paulo, na parcela e no avulso, inclusive na virada do mês.
func TestComprovante_BaixaNoDiaDeSaoPaulo(t *testing.T) {
	m := novaMesa(t)
	p := parcelas(m.novo(t, "a", duasDe1000))[0]["id"].(string)
	for _, corpo := range []string{`{"parcelaId":"` + p + `"}`, `{"avulso":true,"ciente":["pagamento_repetido"]}`} {
		id := m.comprovante(t, "a", 100000)
		m.mudar(t, `UPDATE comprovantes SET pago_em = '2026-11-01' WHERE id = $1`, id)
		if st, d := m.confirmar(t, id, corpo); st != http.StatusOK {
			t.Fatalf("confirmar %s = %d %v", corpo, st, d)
		}
	}
	if n := m.contar(t, `SELECT count(*) FROM parcelas_honorario WHERE id = $1 AND (pago_em AT TIME ZONE 'America/Sao_Paulo')::date = '2026-11-01'`, p); n != 1 {
		t.Error("a parcela não ficou paga em 01/11 em São Paulo")
	}
	for mes, quero := range map[string]int{"2026-10": 0, "2026-11": 2} {
		_, d := m.pedir(t, "a", http.MethodGet, "/v1/financeiro/notas-fiscais?mes="+mes, "")
		pagamentos := 0
		for _, n := range d["itens"].([]any) {
			pagamentos += int(n.(map[string]any)["pagamentos"].(float64))
		}
		if pagamentos != quero {
			t.Errorf("pagamentos em %s = %d, quero %d", mes, pagamentos, quero)
		}
	}
}

// Item 26a na leitura: a segunda foto do mesmo pagamento não baixa sozinha; a de outro dia baixa.
func TestLerComprovantes_RepetidoNaoBaixaSozinho(t *testing.T) {
	m := novaMesa(t)
	m.novo(t, "a", duasDe1000)
	modelo := &modeloFalso{texto: `{"eh_comprovante":true,"valor":1000,"pago_em":"2026-10-30","confianca":"alta"}`}
	w := leitorFalso(m, modelo, true)
	for i, passo := range []struct {
		sha    string
		texto  string
		pagas  int
		espera int
	}{
		{"foto-1", modelo.texto, 1, 0},
		{"foto-2", modelo.texto, 1, 1},
		{"foto-3", `{"eh_comprovante":true,"valor":1000,"pago_em":"2026-11-30","confianca":"alta"}`, 2, 1},
	} {
		msg := m.imagemRecebida(t, "a")
		m.mudar(t, `UPDATE midias SET sha256 = $2 WHERE mensagem_id = $1`, msg, passo.sha)
		modelo.texto = passo.texto
		if err := w.Work(t.Context(), nil); err != nil {
			t.Fatal(err)
		}
		if pagas, espera := m.pagas(t, "a"), len(m.aConfirmar(t, "a")); pagas != passo.pagas || espera != passo.espera {
			t.Fatalf("passo %d: pagas %d, a confirmar %d; quero %d e %d", i+1, pagas, espera, passo.pagas, passo.espera)
		}
	}
}
