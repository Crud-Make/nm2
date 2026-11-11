package controladoria

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 031-C, parte 2, pelas rotas: ver, atribuir e marcar o barema da pasta, carteira e eventos.

const zeroUUID = "00000000-0000-0000-0000-000000000000"

// pastaComBase cria a pasta no escritório do token; ela nasce com os 4 itens da Documentação Básica.
func (c carteira) pastaComBase(t *testing.T, token string) string {
	t.Helper()
	return c.criar(t, token, `{"nome":"Maria","area":"previdenciario"}`)
}

func (c carteira) barema(t *testing.T, token, cliente string) map[string]any {
	t.Helper()
	st, b := c.pedir(t, token, http.MethodGet, "/v1/clientes/"+cliente+"/barema", "")
	if st != http.StatusOK {
		t.Fatalf("ver barema = %d %v", st, b)
	}
	return b
}

func itemDoBarema(b map[string]any, i int) string {
	return b["itens"].([]any)[i].(map[string]any)["id"].(string)
}

func (c carteira) marcar(t *testing.T, token, item, status string) int {
	t.Helper()
	st, _ := c.pedir(t, token, http.MethodPatch, "/v1/itens-barema/"+item, `{"status":"`+status+`"}`)
	return st
}

func TestBarema_401(t *testing.T) {
	c := novoBarema(t)
	for _, p := range [][2]string{{http.MethodGet, "/v1/clientes/" + zeroUUID + "/barema"},
		{http.MethodPost, "/v1/clientes/" + zeroUUID + "/barema"}, {http.MethodPatch, "/v1/itens-barema/" + zeroUUID}} {
		if st, _ := c.pedir(t, "", p[0], p[1], `{}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", p[0], p[1], st)
		}
	}
}

// Cenários 3 e 28: atendente lê e marca; quem marcou fica gravado; recebidos e percentual arredondado.
func TestBarema_AtendenteMarcaELe(t *testing.T) {
	c := novoBarema(t)
	id := c.pastaComBase(t, "a")
	b := c.barema(t, "a", id)
	if b["total"] != 4.0 || b["recebidos"] != 0.0 || b["percentual"] != 0.0 {
		t.Fatalf("barema novo = %v", b)
	}
	item := itemDoBarema(b, 0)
	if st := c.marcar(t, "a", item, "recebido"); st != http.StatusNoContent {
		t.Fatalf("marcar = %d", st)
	}
	b = c.barema(t, "a", id)
	primeiro := b["itens"].([]any)[0].(map[string]any)
	var quem string
	if err := c.pool.QueryRow(t.Context(), `SELECT u.nome FROM itens_barema i JOIN usuarios u ON u.id = i.atualizado_por
		WHERE i.id = $1`, item).Scan(&quem); err != nil || quem != "Ana" || primeiro["atualizadoPor"] == nil {
		t.Errorf("quem marcou = %q %v %v", quem, primeiro["atualizadoPor"], err)
	}
	if b["recebidos"] != 1.0 || b["percentual"] != 25.0 || primeiro["status"] != "recebido" {
		t.Errorf("depois de marcar = %v", b)
	}
}

// Cenários 2, 4 e 28: a linha da carteira e o resumo contam os documentos; corpo e chave inválidos são 400, status fora da lista 422.
func TestBarema_CarteiraEValidacao(t *testing.T) {
	c := novoBarema(t)
	item := itemDoBarema(c.barema(t, "a", c.pastaComBase(t, "a")), 0)
	c.marcar(t, "a", item, "recebido")
	if st, _ := c.pedir(t, "a", http.MethodPatch, "/v1/itens-barema/"+item, `{"status":"feito"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("status fora da lista = %d, quero 422 (cenário 44)", st)
	}
	for _, ruim := range []string{`{"status":1}`, `{"status":"recebido","x":1}`} {
		if st, _ := c.pedir(t, "a", http.MethodPatch, "/v1/itens-barema/"+item, ruim); st != http.StatusBadRequest {
			t.Errorf("corpo %s = %d, quero 400", ruim, st)
		}
	}
	if st, _ := c.pedir(t, "a", http.MethodPatch, "/v1/itens-barema/"+item, `{"status":"pendente"}`, "Idempotency-Key", "x"); st != http.StatusBadRequest {
		t.Errorf("chave inválida = %d, quero 400", st)
	}
	grande := `{"status":"` + strings.Repeat("x", corpoMaxBarema) + `"}`
	if st, _ := c.pedir(t, "a", http.MethodPatch, "/v1/itens-barema/"+item, grande); st != http.StatusRequestEntityTooLarge {
		t.Errorf("PATCH grande = %d, quero 413", st)
	}
	_, l := c.pedir(t, "a", http.MethodGet, "/v1/clientes", "")
	linha := l["itens"].([]any)[0].(map[string]any)["barema"].(map[string]any)
	_, r := c.pedir(t, "a", http.MethodGet, "/v1/clientes/resumo", "")
	if linha["recebidos"] != 1.0 || linha["total"] != 4.0 || linha["percentual"] != 25.0 || r["documentosPendentes"] != 3.0 {
		t.Errorf("carteira = %v, resumo = %v", linha, r)
	}
}

// Cenário 3: pasta sem item mostra "sem barema" (sem percentual), nunca 100%.
func TestBarema_SemBarema(t *testing.T) {
	c := novoBarema(t)
	id := c.pastaComBase(t, "a")
	if _, err := c.pool.Exec(t.Context(), `DELETE FROM itens_barema WHERE cliente_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if b := c.barema(t, "a", id); b["total"] != 0.0 || b["percentual"] != nil {
		t.Errorf("sem barema = %v", b)
	}
}

func TestProgresso_Arredonda(t *testing.T) {
	for _, x := range [][3]int64{{1, 3, 33}, {2, 3, 67}, {1, 8, 13}, {4, 4, 100}, {0, 5, 0}} {
		if p := progresso(x[0], x[1]); *p.Percentual != x[2] {
			t.Errorf("%d/%d = %d, quero %d", x[0], x[1], *p.Percentual, x[2])
		}
	}
}

// Cenários 26, 27 e 43: atribuir copia os itens; de novo não duplica nem publica outra vez.
func TestBarema_AtribuirDuasVezes(t *testing.T) {
	c := novoBarema(t)
	id := c.pastaComBase(t, "a")
	var modelo string
	for _, m := range c.modelos(t, "a") {
		if m.(map[string]any)["nome"] == "BPC/LOAS" {
			modelo = m.(map[string]any)["id"].(string)
		}
	}
	corpo := `{"modeloId":"` + modelo + `"}`
	for range 2 {
		if st, b := c.pedir(t, "a", http.MethodPost, "/v1/clientes/"+id+"/barema", corpo); st != http.StatusOK || b["total"] != 8.0 {
			t.Fatalf("atribuir = %d %v, quero 8 itens", st, b)
		}
	}
	if n := c.eventos(t, "a", EventoBaremaAtribuido); n != 1 {
		t.Errorf("%s = %d, quero 1", EventoBaremaAtribuido, n)
	}
	if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/clientes/"+id+"/barema", `{"modeloId":"`+zeroUUID+`"}`); st != http.StatusNotFound {
		t.Errorf("modelo inexistente = %d, quero 404", st)
	}
	if st, _ := c.pedir(t, "a", http.MethodPost, "/v1/clientes/"+id+"/barema", `{"modeloId":"x"}`); st != http.StatusBadRequest {
		t.Errorf("modeloId inválido = %d, quero 400", st)
	}
}

// Eventos: recebido sai uma vez; repetir o status ou voltar a pendente não publica.
func TestBarema_EventoRecebidoSoNaTroca(t *testing.T) {
	c := novoBarema(t)
	item := itemDoBarema(c.barema(t, "a", c.pastaComBase(t, "a")), 0)
	for _, s := range []string{"pendente", "recebido", "recebido", "pendente"} {
		if st := c.marcar(t, "a", item, s); st != http.StatusNoContent {
			t.Fatalf("marcar %s = %d", s, st)
		}
	}
	if n := c.eventos(t, "a", EventoItemBaremaRecebido); n != 1 {
		t.Errorf("%s = %d, quero 1", EventoItemBaremaRecebido, n)
	}
}

// Isolamento: o B não lê, não atribui nem marca no barema do A (404), e nada do A muda.
func TestBarema_TenantBNaoMexeNoA(t *testing.T) {
	c := novoBarema(t)
	id := c.pastaComBase(t, "a")
	item := itemDoBarema(c.barema(t, "a", id), 0)
	if st, _ := c.pedir(t, "b", http.MethodGet, "/v1/clientes/"+id+"/barema", ""); st != http.StatusNotFound {
		t.Errorf("B leu o barema do A: %d", st)
	}
	modeloB := c.modelos(t, "b")[1].(map[string]any)["id"].(string)
	if st, _ := c.pedir(t, "b", http.MethodPost, "/v1/clientes/"+id+"/barema", `{"modeloId":"`+modeloB+`"}`); st != http.StatusNotFound {
		t.Errorf("B atribuiu na pasta do A: %d", st)
	}
	modeloA := c.modelos(t, "a")[1].(map[string]any)["id"].(string)
	idB := c.pastaComBase(t, "b")
	if st, _ := c.pedir(t, "b", http.MethodPost, "/v1/clientes/"+idB+"/barema", `{"modeloId":"`+modeloA+`"}`); st != http.StatusNotFound {
		t.Errorf("B usou modelo do A: %d", st)
	}
	if st := c.marcar(t, "b", item, "recebido"); st != http.StatusNotFound {
		t.Errorf("B marcou item do A: %d", st)
	}
	if b := c.barema(t, "a", id); b["recebidos"] != 0.0 || b["total"] != 4.0 {
		t.Errorf("barema do A mudou: %v", b)
	}
}

func (c carteira) eventos(t *testing.T, token, nome string) int {
	t.Helper()
	return testebanco.Eventos(t, c.pool, c.tenant[token], nome)
}
