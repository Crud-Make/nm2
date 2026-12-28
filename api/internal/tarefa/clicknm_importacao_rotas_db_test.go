package tarefa

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// Spec 055-K pelas rotas: só o gestor, token nunca volta nem vai ao log, uma ativa por escritório (409), tenant 404.

type rotasImportacao struct {
	h    http.Handler
	logs *bytes.Buffer
}

func novasRotasImportacao(t *testing.T, s sessoesFalsas) rotasImportacao {
	t.Helper()
	pool := testebanco.Pool(t)
	srv := clickupteste.Novo(t)
	fila, err := river.NewClient(riverpgxv5.New(nil), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	im := Importacoes{Banco: pool, Fila: fila, Cifra: cifraDeTeste(t),
		Cliente: func(token string) *clickup.Cliente { return srv.Cliente(token) }}
	logs := &bytes.Buffer{}
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	return rotasImportacao{h: servidor.New(pool, "teste", RotasClickNMImportacoes(s, im)...), logs: logs}
}

// pedir devolve o status e o corpo cru, para conferir que o token não aparece.
func (ri rotasImportacao) pedir(t *testing.T, quem, metodo, caminho, corpo string, cabecalhos ...string) (int, string) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	r.Header.Set("Cookie", sessao.NomeCookie+"="+quem)
	for i := 0; i+1 < len(cabecalhos); i += 2 {
		r.Header.Set(cabecalhos[i], cabecalhos[i+1])
	}
	w := httptest.NewRecorder()
	ri.h.ServeHTTP(w, r)
	if strings.Contains(w.Body.String(), clickupteste.Token) {
		t.Fatalf("%s %s devolveu o token", metodo, caminho)
	}
	return w.Code, w.Body.String()
}

func campoDoCorpo(t *testing.T, corpo, campo string) any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(corpo), &m); err != nil {
		t.Fatalf("corpo %q: %v", corpo, err)
	}
	return m[campo]
}

func TestRotasImportacaoGestorTokenEAtiva(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	ri := novasRotasImportacao(t, sessoesFalsas{"gestor": gestorDe(a), "atendente": atendenteNovo(t, pool, a), "gestorB": gestorDe(b)})
	base := "/v1/clicknm/importacoes"
	token := `{"token": "` + clickupteste.Token + `"}`
	if st, c := ri.pedir(t, "gestor", http.MethodPost, base+"/workspaces", token); st != http.StatusOK || !strings.Contains(c, `"id":"9001"`) {
		t.Fatalf("workspaces = %d %s", st, c)
	}
	if st, c := ri.pedir(t, "gestor", http.MethodPost, base+"/workspaces", `{"token": "pk_errado"}`); st != http.StatusUnprocessableEntity || campoDoCorpo(t, c, "detail") != "token_invalido" {
		t.Fatalf("token recusado = %d %s, quer 422 token_invalido", st, c)
	}
	criar := `{"token": "` + clickupteste.Token + `", "workspaceId": "9001"}`
	chave := "0194d6a0-0000-7000-8000-000000000001"
	st, c := ri.pedir(t, "gestor", http.MethodPost, base, criar, "Idempotency-Key", chave)
	if st != http.StatusAccepted || campoDoCorpo(t, c, "estado") != "na_fila" || campoDoCorpo(t, c, "temToken") != true {
		t.Fatalf("criar = %d %s", st, c)
	}
	id := campoDoCorpo(t, c, "id").(string)
	if st, c2 := ri.pedir(t, "gestor", http.MethodPost, base, criar, "Idempotency-Key", chave); st != http.StatusAccepted || campoDoCorpo(t, c2, "id") != id {
		t.Fatalf("repetir com a mesma chave = %d %s, quer a mesma", st, c2)
	}
	if st, _ := ri.pedir(t, "gestor", http.MethodPost, base, criar); st != http.StatusConflict {
		t.Fatalf("segunda ativa = %d, quer 409", st)
	}
	conferirPapelETenant(t, ri, base, id)
	conferirTokenERetomar(t, ri, pool, base+"/"+id)
	if strings.Contains(ri.logs.String(), clickupteste.Token) {
		t.Fatal("o token apareceu no log")
	}
}

func conferirPapelETenant(t *testing.T, ri rotasImportacao, base, id string) {
	t.Helper()
	for _, p := range [][2]string{{http.MethodGet, base}, {http.MethodGet, base + "/" + id}, {http.MethodPost, base + "/workspaces"},
		{http.MethodPost, base + "/espacos"}, {http.MethodPost, base},
		{http.MethodPost, base + "/" + id + "/retomar"}, {http.MethodDelete, base + "/" + id + "/token"}} {
		if st, _ := ri.pedir(t, "atendente", p[0], p[1], `{}`); st != http.StatusForbidden {
			t.Errorf("atendente em %s %s = %d, quer 403", p[0], p[1], st)
		}
	}
	for _, p := range [][2]string{{http.MethodGet, base + "/" + id}, {http.MethodPost, base + "/" + id + "/retomar"}, {http.MethodDelete, base + "/" + id + "/token"}} {
		if st, _ := ri.pedir(t, "gestorB", p[0], p[1], ``); st != http.StatusNotFound {
			t.Errorf("gestor do B em %s %s = %d, quer 404", p[0], p[1], st)
		}
	}
	if st, c := ri.pedir(t, "gestorB", http.MethodGet, base, ""); st != http.StatusOK || strings.Contains(c, id) {
		t.Errorf("lista do B = %d %s, não pode ter a do A", st, c)
	}
}

func conferirTokenERetomar(t *testing.T, ri rotasImportacao, pool *pgxpool.Pool, caminho string) {
	t.Helper()
	for range 2 {
		if st, _ := ri.pedir(t, "gestor", http.MethodDelete, caminho+"/token", ""); st != http.StatusNoContent {
			t.Fatalf("apagar token = %d, quer 204 (repetir também)", st)
		}
	}
	if st, c := ri.pedir(t, "gestor", http.MethodGet, caminho, ""); st != http.StatusOK || campoDoCorpo(t, c, "temToken") != false {
		t.Fatalf("ver depois de apagar = %d %s", st, c)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE importacoes SET estado = 'falhou', motivo = 'token_invalido' WHERE id = $1`,
		strings.TrimPrefix(caminho, "/v1/clicknm/importacoes/")); err != nil {
		t.Fatal(err)
	}
	if st, c := ri.pedir(t, "gestor", http.MethodPost, caminho+"/retomar", ""); st != http.StatusUnprocessableEntity || campoDoCorpo(t, c, "detail") != "sem_token" {
		t.Fatalf("retomar sem token = %d %s, quer 422", st, c)
	}
	novo := `{"token": "` + clickupteste.Token + `"}`
	if st, c := ri.pedir(t, "gestor", http.MethodPost, caminho+"/retomar", novo); st != http.StatusAccepted || campoDoCorpo(t, c, "estado") != "na_fila" || campoDoCorpo(t, c, "temToken") != true {
		t.Fatalf("retomar com token novo = %d %s", st, c)
	}
}

// Spec 102, cenário 1: listar os espaços, criar com os escolhidos e recusar o que o token não vê.
func TestRotasImportacaoPorEspaco(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	ri := novasRotasImportacao(t, sessoesFalsas{"gestor": gestorDe(a), "atendente": atendenteNovo(t, pool, a), "gestorB": gestorDe(b)})
	base := "/v1/clicknm/importacoes"
	corpo := func(token, workspace, espacos string) string {
		return `{"token": "` + token + `", "workspaceId": "` + workspace + `"` + espacos + `}`
	}
	muitos := make([]string, 101)
	for i := range muitos {
		muitos[i] = strconv.Itoa(i)
	}
	cheia, _ := json.Marshal(muitos)
	for _, c := range []struct {
		nome, quem, caminho, corpo string
		status                     int
		detalhe                    any
	}{
		{"listar sem sessão", "ninguem", "/espacos", corpo(clickupteste.Token, "9001", ""), http.StatusUnauthorized, nil},
		{"listar como atendente", "atendente", "/espacos", corpo(clickupteste.Token, "9001", ""), http.StatusForbidden, nil},
		{"listar sem workspace", "gestor", "/espacos", corpo(clickupteste.Token, "", ""), http.StatusBadRequest, nil},
		{"listar com token recusado", "gestor", "/espacos", corpo("pk_errado", "9001", ""), http.StatusUnprocessableEntity, "token_invalido"},
		{"listar outro workspace", "gestor", "/espacos", corpo(clickupteste.Token, "9999", ""), http.StatusUnprocessableEntity, "workspace"},
		{"criar com espaço que o token não vê", "gestor", "", corpo(clickupteste.Token, "9001", `, "espacoIds": ["7001", "7999"]`), http.StatusUnprocessableEntity, "espaco"},
		{"criar com espaço repetido", "gestor", "", corpo(clickupteste.Token, "9001", `, "espacoIds": ["7001", "7001"]`), http.StatusBadRequest, nil},
		{"criar com id vazio", "gestor", "", corpo(clickupteste.Token, "9001", `, "espacoIds": [""]`), http.StatusBadRequest, nil},
		{"criar com 101 espaços", "gestor", "", corpo(clickupteste.Token, "9001", `, "espacoIds": `+string(cheia)), http.StatusBadRequest, nil},
	} {
		st, resposta := ri.pedir(t, c.quem, http.MethodPost, base+c.caminho, c.corpo)
		if st != c.status || (c.detalhe != nil && campoDoCorpo(t, resposta, "detail") != c.detalhe) {
			t.Errorf("%s = %d %s, quer %d %v", c.nome, st, resposta, c.status, c.detalhe)
		}
	}
	st, c := ri.pedir(t, "gestor", http.MethodPost, base+"/espacos", corpo(clickupteste.Token, "9001", ""))
	if st != http.StatusOK || strings.TrimSpace(c) != `{"itens":[{"id":"7001","nome":"Espaço privado","privado":true}]}` {
		t.Fatalf("espaços = %d %s", st, c)
	}
	st, c = ri.pedir(t, "gestorB", http.MethodPost, base, corpo(clickupteste.Token, "9001", ""))
	if st != http.StatusAccepted || !strings.Contains(c, `"espacoIds":[]`) {
		t.Fatalf("criar sem escolher = %d %s, quer espacoIds vazio", st, c)
	}
	conferirCompleta(t, ri, pool, base, corpo(clickupteste.Token, "9001", `, "espacoIds": ["7001"]`))
}

// conferirCompleta cria com um espaço e roda de novo a concluída: o marco fica, e com completa sai; o B leva 404.
func conferirCompleta(t *testing.T, ri rotasImportacao, pool *pgxpool.Pool, base, corpo string) {
	t.Helper()
	st, c := ri.pedir(t, "gestor", http.MethodPost, base, corpo)
	if st != http.StatusAccepted || !strings.Contains(c, `"espacoIds":["7001"]`) || campoDoCorpo(t, c, "sincronizadaAte") != nil {
		t.Fatalf("criar com um espaço = %d %s", st, c)
	}
	id := campoDoCorpo(t, c, "id").(string)
	if st, _ := ri.pedir(t, "gestorB", http.MethodPost, base+"/"+id+"/retomar", `{"completa": true}`); st != http.StatusNotFound {
		t.Fatalf("retomar do B = %d, quer 404", st)
	}
	for _, completa := range []bool{false, true} {
		if _, err := pool.Exec(t.Context(), `UPDATE importacoes SET estado = 'concluida', concluida_em = now(), iniciada_em = now(),
			sincronizada_ate = now() WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		st, c := ri.pedir(t, "gestor", http.MethodPost, base+"/"+id+"/retomar", `{"completa": `+strconv.FormatBool(completa)+`}`)
		if st != http.StatusAccepted || (campoDoCorpo(t, c, "sincronizadaAte") == nil) != completa || campoDoCorpo(t, c, "iniciadaEm") != nil {
			t.Fatalf("retomar completa=%v = %d %s", completa, st, c)
		}
	}
}
