package tarefa

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/back/internal/tarefa/clickup/clickupteste"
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
