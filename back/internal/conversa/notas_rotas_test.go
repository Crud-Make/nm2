package conversa

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// pedirComCorpo é o pedir com corpo JSON; o Content-Length segue o corpo, como no navegador.
func (c caixaDeTeste) pedirComCorpo(t *testing.T, token, caminho, corpo string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w.Code, resp
}

func TestRotasNotas(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	a.receber(t, "whatsapp", "551170", "n1", base)
	conversa := a.todas(t, Filtro{})[0].ID
	ana, bruno := a.atendente(t, "Ana"), b.atendente(t, "Bruno")
	nomes := map[pgtype.UUID]string{ana: "Ana", bruno: "Bruno"}
	c := novaCaixaDeTeste(t, a, nomes)
	c.logar("ana", a, ana)
	c.logar("bruno", b, bruno) // outro escritório
	url := "/v1/conversas/" + conversa.String() + "/notas"

	if st, _ := c.pedir(t, "", http.MethodGet, url); st != http.StatusUnauthorized {
		t.Errorf("GET sem sessão = %d, quero 401", st)
	}
	if st, _ := c.pedirComCorpo(t, "", url, `{"texto":"x"}`); st != http.StatusUnauthorized {
		t.Errorf("POST sem sessão = %d, quero 401", st)
	}
	if st, _ := c.pedir(t, "ana", http.MethodGet, "/v1/conversas/contagem"); st != http.StatusOK {
		t.Errorf("contagem = %d, quero 200", st)
	}
	if st, _ := c.pedir(t, "", http.MethodGet, "/v1/conversas/contagem"); st != http.StatusUnauthorized {
		t.Errorf("contagem sem sessão = %d, quero 401", st)
	}
	// A contagem não leva a busca (spec 012, item 7); só a lista recusa a busca curta.
	if st, _ := c.pedir(t, "ana", http.MethodGet, "/v1/conversas?busca=a"); st != http.StatusBadRequest {
		t.Errorf("GET /v1/conversas?busca=a = %d, quero 400 (busca curta)", st)
	}

	notaDaAna(t, c, url)
	outroTenantEntrada(t, c, url)
	limitesDaNota(t, c, url)

	// A nota fica só nela: nenhuma mensagem nova, nada na fila de envio, prévia intacta.
	var mensagens, envios int
	err := pool.QueryRow(t.Context(), `SELECT count(*) FILTER (WHERE direcao = 'saida'), count(*) FROM mensagens WHERE tenant_id = $1`, a.tenant).Scan(&envios, &mensagens)
	if err != nil || envios != 0 || mensagens != 1 {
		t.Errorf("mensagens depois das notas: %d saídas de %d (%v), quero 0 de 1", envios, mensagens, err)
	}
}

func notaDaAna(t *testing.T, c caixaDeTeste, url string) {
	t.Helper()
	st, nota := c.pedirComCorpo(t, "ana", url, `{"texto":"Cliente pediu retorno amanhã."}`)
	autor, _ := nota["autor"].(map[string]any)
	if st != http.StatusCreated || nota["texto"] != "Cliente pediu retorno amanhã." || autor["nome"] != "Ana" {
		t.Fatalf("POST nota = %d %v, quero 201 com texto e autor Ana", st, nota)
	}
	_, lista := c.pedir(t, "ana", http.MethodGet, url)
	if itens, _ := lista["itens"].([]any); len(itens) != 1 {
		t.Errorf("notas = %v, quero 1", lista)
	}

}

func outroTenantEntrada(t *testing.T, c caixaDeTeste, url string) {
	t.Helper()
	// Outro escritório: 404 nas duas, e a conversa é conferida antes de o corpo ser lido (corpo inválido também dá 404).
	if st, _ := c.pedir(t, "bruno", http.MethodGet, url); st != http.StatusNotFound {
		t.Errorf("GET de outro tenant = %d, quero 404", st)
	}
	for _, corpo := range []string{`{"texto":"invasão"}`, `isto não é json`} {
		if st, _ := c.pedirComCorpo(t, "bruno", url, corpo); st != http.StatusNotFound {
			t.Errorf("POST de outro tenant (%q) = %d, quero 404", corpo, st)
		}
	}
	if st, _ := c.pedirComCorpo(t, "ana", "/v1/conversas/nao-e-uuid/notas", `{"texto":"x"}`); st != http.StatusNotFound {
		t.Errorf("id malformado = %d, quero 404", st)
	}

}

func limitesDaNota(t *testing.T, c caixaDeTeste, url string) {
	t.Helper()
	if st, _ := c.pedirComCorpo(t, "ana", url, `{"texto":"`+strings.Repeat("x", 8192)+`"}`); st != http.StatusRequestEntityTooLarge {
		t.Errorf("corpo grande = %d, quero 413", st)
	}
	if st, _ := c.pedirComCorpo(t, "ana", url, `{"texto":"`+strings.Repeat("x", 4097)+`"}`); st != http.StatusBadRequest {
		t.Errorf("nota com 4097 caracteres = %d, quero 400", st)
	}
	for _, corpo := range []string{`{"texto":""}`, `{"texto":"   "}`, `{}`} {
		if st, _ := c.pedirComCorpo(t, "ana", url, corpo); st != http.StatusBadRequest {
			t.Errorf("corpo %s = %d, quero 400", corpo, st)
		}
	}
}
