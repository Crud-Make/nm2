package financeiro

import (
	"net/http"
	"testing"
)

// Spec 038-A pelas rotas: criar, listar, baixar, desfazer, cancelar, idempotência, eventos, 401, 403 e tenant.

const parcelado = `{"contatoId":"CONTATO","descricao":"Ação previdenciária","valorTotalCentavos":100000,"forma":"parcelado","parcelas":3,"primeiroVencimento":"2027-01-31"}`

func TestHonorarios_401(t *testing.T) {
	m := novaMesa(t)
	for _, r := range [][2]string{
		{http.MethodGet, "/v1/honorarios"}, {http.MethodPost, "/v1/honorarios"},
		{http.MethodPost, "/v1/parcelas/x/baixar"}, {http.MethodPost, "/v1/parcelas/x/reabrir"},
	} {
		if st, _ := m.pedir(t, "", r[0], r[1], "{}"); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}

func TestCriarHonorario_ParcelasEmUmaTransacao(t *testing.T) {
	m := novaMesa(t)
	d := m.novo(t, "a", parcelado)
	ps := parcelas(d)
	if len(ps) != 3 || d["situacao"] != "ativo" || d["valorTotalCentavos"] != float64(100000) {
		t.Fatalf("honorário = %v", d)
	}
	valores := []float64{33333, 33333, 33334}
	datas := []string{"2027-01-31", "2027-02-28", "2027-03-31"}
	for i, p := range ps {
		if p["valorCentavos"] != valores[i] || p["vencimento"] != datas[i] || p["situacao"] != "aberta" || p["vencida"] != false {
			t.Errorf("parcela %d = %v", i+1, p)
		}
	}
	contato := d["contato"].(map[string]any)
	if contato["telefone"] != "5511999990000" || d["clienteId"] != m.cliente["a"].String() {
		t.Errorf("contato/cliente = %v %v", contato, d["clienteId"])
	}
	if n := m.eventos(t, "a", "honorario.criado.v1"); n != 1 {
		t.Errorf("honorario.criado.v1 = %d, quero 1", n)
	}
}

func TestCriarHonorario_AvistaEExito(t *testing.T) {
	m := novaMesa(t)
	avista := m.novo(t, "a", `{"contatoId":"CONTATO","descricao":"Consulta","valorTotalCentavos":5000,"forma":"avista","parcelas":7,"primeiroVencimento":"2026-01-10"}`)
	if ps := parcelas(avista); len(ps) != 1 || ps[0]["valorCentavos"] != float64(5000) || ps[0]["vencida"] != true {
		t.Errorf("à vista = %v", ps)
	}
	exito := m.novo(t, "a", `{"contatoId":"CONTATO","descricao":"Êxito","valorTotalCentavos":300000,"forma":"exito"}`)
	if len(exito["parcelas"].([]any)) != 0 {
		t.Errorf("êxito com parcelas: %v", exito["parcelas"])
	}
}

func TestCriarHonorario_Invalido(t *testing.T) {
	m := novaMesa(t)
	c := m.contato["a"].String()
	casos := map[string]int{
		`{"contatoId":"` + c + `","descricao":"x","valorTotalCentavos":0,"forma":"avista","primeiroVencimento":"2027-01-01"}`:                     422,
		`{"contatoId":"` + c + `","descricao":"x","valorTotalCentavos":100,"forma":"parcelado","parcelas":121,"primeiroVencimento":"2027-01-01"}`: 422,
		`{"contatoId":"` + c + `","descricao":"x","valorTotalCentavos":100,"forma":"parcelado","parcelas":0,"primeiroVencimento":"2027-01-01"}`:   422,
		`{"contatoId":"` + c + `","descricao":"x","valorTotalCentavos":100,"forma":"avista"}`:                                                     422,
		`{"contatoId":"` + c + `","descricao":" ","valorTotalCentavos":100,"forma":"exito"}`:                                                      422,
		`{"contatoId":"` + c + `","descricao":"x","valorTotalCentavos":2,"forma":"parcelado","parcelas":3,"primeiroVencimento":"2027-01-01"}`:     422,
		`{"contatoId":"` + c + `","descricao":"x","valorTotalCentavos":1.5,"forma":"avista","primeiroVencimento":"2027-01-01"}`:                   400,
		`{"contatoId":"` + c + `","descricao":"x","valorTotalCentavos":100,"forma":"exito","extra":1}`:                                            400,
	}
	for corpo, quero := range casos {
		if st, d := m.pedir(t, "a", http.MethodPost, "/v1/honorarios", corpo); st != quero {
			t.Errorf("%s = %d %v, quero %d", corpo, st, d, quero)
		}
	}
}

func TestCriarHonorario_Idempotente(t *testing.T) {
	m := novaMesa(t)
	chave := "0190f0d6-1c2b-7000-8000-000000000001"
	um := m.novo(t, "a", parcelado, "Idempotency-Key", chave)
	dois := m.novo(t, "a", parcelado, "Idempotency-Key", chave)
	if um["id"] != dois["id"] || len(parcelas(dois)) != 3 {
		t.Errorf("repetição criou outro: %v x %v", um["id"], dois["id"])
	}
	if n := m.eventos(t, "a", "honorario.criado.v1"); n != 1 {
		t.Errorf("honorario.criado.v1 = %d, quero 1", n)
	}
}

func TestListarHonorarios_FiltrosETenant(t *testing.T) {
	m := novaMesa(t)
	m.novo(t, "a", parcelado)
	segundo := m.novo(t, "a", `{"contatoId":"CONTATO","descricao":"Divórcio","valorTotalCentavos":10,"forma":"exito"}`)
	m.novo(t, "b", parcelado)
	_, d := m.pedir(t, "a", http.MethodGet, "/v1/honorarios", "")
	itens := d["itens"].([]any)
	if d["total"] != float64(2) || len(itens) != 2 || itens[0].(map[string]any)["id"] != segundo["id"] {
		t.Fatalf("lista do A = %v", d)
	}
	for caminho, quero := range map[string]float64{
		"/v1/honorarios?busca=div%C3%B3rcio":                1,
		"/v1/honorarios?busca=maria":                        2,
		"/v1/honorarios?busca=souza+m%C3%A1ria":             2,
		"/v1/honorarios?cliente=" + m.cliente["a"].String(): 2,
		"/v1/honorarios?cliente=" + m.cliente["b"].String(): 0,
		"/v1/honorarios?contato=" + m.contato["b"].String(): 0,
	} {
		if _, d := m.pedir(t, "a", http.MethodGet, caminho, ""); d["total"] != quero {
			t.Errorf("%s total = %v, quero %v", caminho, d["total"], quero)
		}
	}
	if st, _ := m.pedir(t, "a", http.MethodGet, "/v1/honorarios?cliente=x", ""); st != http.StatusBadRequest {
		t.Errorf("cliente inválido = %d, quero 400", st)
	}
}

func TestCriarHonorario_ContatoDoOutroEscritorio(t *testing.T) {
	m := novaMesa(t)
	corpo := `{"contatoId":"` + m.contato["b"].String() + `","descricao":"x","valorTotalCentavos":10,"forma":"exito"}`
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/honorarios", corpo); st != http.StatusNotFound {
		t.Errorf("contato do B = %d, quero 404", st)
	}
}

func TestHonorarioCriado_LevaParcelas(t *testing.T) {
	m := novaMesa(t)
	quero := map[string]string{}
	for corpo, n := range map[string]string{
		parcelado: "3",
		`{"contatoId":"CONTATO","descricao":"x","valorTotalCentavos":10,"forma":"avista","parcelas":5,"primeiroVencimento":"2027-01-10"}`: "1",
		`{"contatoId":"CONTATO","descricao":"x","valorTotalCentavos":10,"forma":"exito"}`:                                                 "0",
	} {
		quero[m.novo(t, "a", corpo)["id"].(string)] = n
	}
	linhas, err := m.pool.Query(t.Context(), `SELECT dados->>'honorarioId', dados->>'parcelas' FROM eventos
		WHERE tenant_id = $1 AND nome = 'honorario.criado.v1'`, m.tenant["a"])
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	vistos := 0
	for linhas.Next() {
		var id, n string
		if err := linhas.Scan(&id, &n); err != nil {
			t.Fatal(err)
		}
		vistos++
		if quero[id] != n {
			t.Errorf("honorário %s: parcelas = %q, quero %q", id, n, quero[id])
		}
	}
	if vistos != 3 {
		t.Errorf("eventos = %d, quero 3", vistos)
	}
}
