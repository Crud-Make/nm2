package financeiro

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// imagensFalsas responde 204 no lugar do arquivo: o teste confere só quem chega até a imagem.
type imagensFalsas struct{}

func (imagensFalsas) ServirDaMensagem(w http.ResponseWriter, _ *http.Request, _, _ pgtype.UUID) {
	w.WriteHeader(http.StatusNoContent)
}

// comprovante grava um comprovante novo do contato do escritório, como o job ler-comprovantes faria.
func (m mesa) comprovante(t *testing.T, escritorio string, valor int64) string {
	t.Helper()
	tenant, contato := m.tenant[escritorio], m.contato[escritorio]
	conv := m.inserir(t, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
		VALUES ($1, $2, 'whatsapp', now()) ON CONFLICT ON CONSTRAINT conversas_tenant_id_contato_id_canal_numero_key DO UPDATE SET canal = EXCLUDED.canal
		RETURNING id`, tenant, contato)
	msg := m.inserir(t, `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		VALUES ($1, $2, 'whatsapp', uuidv7()::text, 'entrada', 'image', '{}', 'recebida', now()) RETURNING id`, tenant, conv)
	id := m.inserir(t, `INSERT INTO comprovantes (tenant_id, contato_id, mensagem_id, valor_centavos, pago_em, confianca)
		VALUES ($1, $2, $3, $4, '2026-10-30', 'alta') RETURNING id`, tenant, contato, msg, valor)
	return id.String()
}

func (m mesa) aConfirmar(t *testing.T, token string) []any {
	t.Helper()
	st, d := m.pedir(t, token, http.MethodGet, "/v1/comprovantes", "")
	if st != http.StatusOK {
		t.Fatalf("listar = %d %v", st, d)
	}
	return d["itens"].([]any)
}

// Itens 25 e 26: sugere a parcela de valor igual e confirmar a baixa com a data do comprovante; decidir de novo é 409.
func TestComprovante_SugereValorIgualEConfirma(t *testing.T) {
	m := novaMesa(t)
	m.novo(t, "a", `{"contatoId":"CONTATO","descricao":"x","valorTotalCentavos":200,"forma":"parcelado","parcelas":2,"primeiroVencimento":"2027-01-10"}`)
	h := m.novo(t, "a", `{"contatoId":"CONTATO","descricao":"y","valorTotalCentavos":300,"forma":"avista","primeiroVencimento":"2027-03-10"}`)
	id := m.comprovante(t, "a", 300)
	c := m.aConfirmar(t, "a")[0].(map[string]any)
	sug, _ := c["sugestao"].(map[string]any)
	if sug == nil || sug["parcelaId"] != parcelas(h)[0]["id"] || c["motivoSugestao"] != motivoValorIgual {
		t.Fatalf("sugestão = %v (%v)", sug, c["motivoSugestao"])
	}
	st, d := m.pedir(t, "a", http.MethodPost, "/v1/comprovantes/"+id+"/confirmar", "")
	if st != http.StatusOK || d["parcelaId"] != sug["parcelaId"] {
		t.Fatalf("confirmar = %d %v", st, d)
	}
	var situacao, pago string
	if err := m.pool.QueryRow(t.Context(), `SELECT h.situacao, to_char(p.pago_em, 'YYYY-MM-DD') FROM parcelas_honorario p
		JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id WHERE p.id = $1`, sug["parcelaId"]).Scan(&situacao, &pago); err != nil {
		t.Fatal(err)
	}
	if situacao != "quitado" || pago != "2026-10-30" {
		t.Errorf("honorário %s, pago em %s; quero quitado em 2026-10-30", situacao, pago)
	}
	if n := m.eventos(t, "a", "parcela.baixada.v1"); n != 1 {
		t.Errorf("parcela.baixada.v1 = %d, quero 1", n)
	}
	for _, acao := range []string{"confirmar", "descartar"} {
		if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/comprovantes/"+id+"/"+acao, ""); st != http.StatusConflict {
			t.Errorf("%s já decidido = %d, quero 409", acao, st)
		}
	}
	if len(m.aConfirmar(t, "a")) != 0 {
		t.Error("confirmado ainda na lista a confirmar")
	}
}

// Item 25: sem valor igual, a mais antiga em aberto; sem parcela, confirmar é recebimento avulso.
func TestComprovante_MaisAntigaEAvulso(t *testing.T) {
	m := novaMesa(t)
	avulso := m.comprovante(t, "a", 999)
	if c := m.aConfirmar(t, "a")[0].(map[string]any); c["sugestao"] != nil || c["motivoSugestao"] != motivoAvulso {
		t.Errorf("sem parcela = %v", c)
	}
	h := m.novo(t, "a", `{"contatoId":"CONTATO","descricao":"x","valorTotalCentavos":200,"forma":"parcelado","parcelas":2,"primeiroVencimento":"2027-01-10"}`)
	c := m.aConfirmar(t, "a")[0].(map[string]any)
	if sug, _ := c["sugestao"].(map[string]any); sug == nil || sug["parcelaId"] != parcelas(h)[0]["id"] || c["motivoSugestao"] != motivoMaisAntiga {
		t.Errorf("mais antiga = %v", c)
	}
	if st, d := m.pedir(t, "a", http.MethodPost, "/v1/comprovantes/"+avulso+"/descartar", ""); st != http.StatusOK || d["situacao"] != "descartado" {
		t.Errorf("descartar = %d %v", st, d)
	}
	if n := m.eventos(t, "a", "parcela.baixada.v1"); n != 0 {
		t.Errorf("descarte baixou parcela: %d eventos", n)
	}
}

// Item 26 (novo): a parcela escolhida que já não está aberta dá 409 e nada muda (uma transação).
func TestComprovante_ParcelaNaoAbertaNaoConfirma(t *testing.T) {
	m := novaMesa(t)
	h := m.novo(t, "a", `{"contatoId":"CONTATO","descricao":"x","valorTotalCentavos":200,"forma":"parcelado","parcelas":2,"primeiroVencimento":"2027-01-10"}`)
	p := parcelas(h)[0]["id"].(string)
	m.pedir(t, "a", http.MethodPost, "/v1/parcelas/"+p+"/baixar", "")
	id := m.comprovante(t, "a", 100)
	if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/comprovantes/"+id+"/confirmar", `{"parcelaId":"`+p+`"}`); st != http.StatusConflict {
		t.Errorf("confirmar com parcela paga = %d, quero 409", st)
	}
	if len(m.aConfirmar(t, "a")) != 1 {
		t.Error("o comprovante saiu de novo mesmo sem baixa")
	}
}

// Isolamento e 401: o escritório B não vê, não decide nem abre a imagem do comprovante do A.
func TestComprovante_TenantE401(t *testing.T) {
	m := novaMesa(t)
	id := m.comprovante(t, "a", 100)
	if st, _ := m.pedir(t, "", http.MethodGet, "/v1/comprovantes", ""); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	if len(m.aConfirmar(t, "b")) != 0 {
		t.Error("B vê o comprovante do A")
	}
	for _, c := range []struct{ metodo, acao string }{{http.MethodPost, "confirmar"}, {http.MethodPost, "descartar"}, {http.MethodGet, "imagem"}} {
		if st, _ := m.pedir(t, "b", c.metodo, "/v1/comprovantes/"+id+"/"+c.acao, ""); st != http.StatusNotFound {
			t.Errorf("B %s do A = %d, quero 404", c.acao, st)
		}
	}
	if st, _ := m.pedir(t, "a", http.MethodGet, "/v1/comprovantes/"+id+"/imagem", ""); st != http.StatusNotFound {
		t.Errorf("sem mídia = %d, quero 404", st)
	}
	if len(m.aConfirmar(t, "a")) != 1 {
		t.Error("o comprovante do A mudou")
	}
}
