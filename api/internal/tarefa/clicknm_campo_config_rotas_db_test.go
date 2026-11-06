package tarefa

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-C, parte C1, pelas rotas: o atendente não configura (403), o espaço privado e o campo do B dão 404 e o
// apagar sem confirmar responde 409 com a contagem.

func pedirCampos(t *testing.T, h http.Handler, token, metodo, caminho, corpo string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}

func TestRotasDosCamposPapelPrivadoETenant(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	atendente := atendenteNovo(t, pool, a)
	s := sessoesFalsas{"gestor": gestorDe(a), "atendente": atendente, "gestorB": gestorDe(b)}
	h := servidor.New(pool, "teste", RotasClickNMCampos(s, pool)...)
	arv := novaArvoreCampos(t, q, a)
	lista := "/v1/clicknm/listas/" + arv.lista1.String() + "/campos"

	corpo := `{"nome": "Fase", "tipo": "texto", "dono": {"tipo": "lista", "id": "` + arv.lista1.String() + `"}}`
	if st, _ := pedirCampos(t, h, "atendente", http.MethodPost, "/v1/clicknm/campos", corpo); st != http.StatusForbidden {
		t.Fatalf("atendente criando campo = %d, quer 403", st)
	}
	st, c := pedirCampos(t, h, "gestor", http.MethodPost, "/v1/clicknm/campos", corpo)
	if st != http.StatusCreated {
		t.Fatalf("gestor criando campo = %d %v", st, c)
	}
	campo := "/v1/clicknm/campos/" + c["id"].(string)
	for _, p := range [][2]string{{http.MethodPatch, campo}, {http.MethodDelete, campo}, {http.MethodGet, "/v1/clicknm/campos"}, {http.MethodPut, lista + "/" + c["id"].(string)}} {
		if st, _ := pedirCampos(t, h, "atendente", p[0], p[1], `{"nome": "x"}`); st != http.StatusForbidden {
			t.Errorf("atendente em %s %s = %d, quer 403", p[0], p[1], st)
		}
	}
	if st, d := pedirCampos(t, h, "atendente", http.MethodGet, lista, ""); st != http.StatusOK || len(d["itens"].([]any)) != 1 {
		t.Fatalf("atendente lendo os campos da lista = %d %v", st, d)
	}
	if st, _ := pedirCampos(t, h, "gestorB", http.MethodPatch, campo, `{"nome": "x"}`); st != http.StatusNotFound {
		t.Errorf("gestor do B editando campo do A = %d, quer 404", st)
	}
	if st, _ := pedirCampos(t, h, "gestorB", http.MethodGet, lista, ""); st != http.StatusNotFound {
		t.Errorf("gestor do B lendo a lista do A = %d, quer 404", st)
	}
	gravarValor(t, q, a, criar(t, q, a, db.CriarTarefaParams{}).ID, uuidDe(t, c["id"].(string)), `"oi"`)
	if st, d := pedirCampos(t, h, "gestor", http.MethodDelete, campo, ""); st != http.StatusConflict || d["valores"] != float64(1) {
		t.Fatalf("apagar com valores sem confirmar = %d %v, quer 409 com valores 1", st, d)
	}
	if st, _ := pedirCampos(t, h, "gestor", http.MethodDelete, campo+"?confirmar=true", ""); st != http.StatusNoContent {
		t.Fatalf("apagar confirmado = %d", st)
	}

	privado, err := q.CriarEspaco(t.Context(), db.CriarEspacoParams{TenantID: a.tenant, Nome: "Sócios", Privado: true, Ordem: "z"})
	if err != nil {
		t.Fatal(err)
	}
	listaPrivada, err := q.CriarLista(t.Context(), db.CriarListaParams{TenantID: a.tenant, EspacoID: privado, Nome: "Sigilo", Ordem: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if st, _ := pedirCampos(t, h, "atendente", http.MethodGet, "/v1/clicknm/listas/"+listaPrivada.String()+"/campos", ""); st != http.StatusNotFound {
		t.Errorf("atendente fora do espaço privado = %d, quer 404", st)
	}
}
