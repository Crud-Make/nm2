package conversa

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

const urlRespostas = "/v1/respostas-rapidas"

type respostasDeTeste struct {
	h      http.Handler
	sessao sessoesFalsas
	pool   *pgxpool.Pool
}

// novasRespostasDeTeste monta as rotas com ana e bia (atendentes) e gil (gestor) no A, e bruno (admin) no B.
func novasRespostasDeTeste(t *testing.T) (respostasDeTeste, escritorio) {
	t.Helper()
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	s := sessoesFalsas{
		"ana":   {TenantID: a.tenant, UsuarioID: a.atendente(t, "Ana"), Papel: sessao.Atendente},
		"bia":   {TenantID: a.tenant, UsuarioID: a.atendente(t, "Bia"), Papel: sessao.Atendente},
		"gil":   {TenantID: a.tenant, UsuarioID: a.atendente(t, "Gil"), Papel: sessao.Gestor},
		"bruno": {TenantID: b.tenant, UsuarioID: b.atendente(t, "Bruno"), Papel: sessao.Admin},
	}
	return respostasDeTeste{h: servidor.New(pool, "teste", RotasRespostasRapidas(s, pool)...), sessao: s, pool: pool}, a
}

// pedir faz a requisição; token vazio vai sem cookie, chave vazia sem Idempotency-Key.
func (c respostasDeTeste) pedir(t *testing.T, token, metodo, caminho, chave, corpo string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	if chave != "" {
		r.Header.Set("Idempotency-Key", chave)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w.Code, resp
}

func (c respostasDeTeste) criar(t *testing.T, token, corpo string) string {
	t.Helper()
	st, r := c.pedir(t, token, http.MethodPost, urlRespostas, "", corpo)
	if st != http.StatusCreated {
		t.Fatalf("POST %s por %s = %d %v, quero 201", corpo, token, st, r)
	}
	id, _ := r["id"].(string)
	return id
}

// titulos devolve os títulos que token vê, na ordem da lista.
func (c respostasDeTeste) titulos(t *testing.T, token, consulta string) []string {
	t.Helper()
	st, r := c.pedir(t, token, http.MethodGet, urlRespostas+consulta, "", "")
	if st != http.StatusOK {
		t.Fatalf("GET por %s = %d, quero 200", token, st)
	}
	itens, _ := r["itens"].([]any)
	var ts []string
	for _, i := range itens {
		ts = append(ts, i.(map[string]any)["titulo"].(string))
	}
	return ts
}

func TestRespostasRapidas_SemSessao401(t *testing.T) {
	c, _ := novasRespostasDeTeste(t)
	id := "/" + pgtype.UUID{Bytes: [16]byte{1}, Valid: true}.String()
	for _, p := range [][2]string{{http.MethodGet, ""}, {http.MethodPost, ""}, {http.MethodPatch, id}, {http.MethodDelete, id}} {
		if st, _ := c.pedir(t, "", p[0], urlRespostas+p[1], "", `{"titulo":"a","texto":"b"}`); st != http.StatusUnauthorized {
			t.Errorf("%s sem sessão = %d, quero 401", p[0], st)
		}
	}
}

// Regras 1 e 9: a pessoa vê as dela e as compartilhadas; só gestor/admin compartilha; outro escritório não vê nada.
func TestRespostasRapidas_QuemVe(t *testing.T) {
	c, _ := novasRespostasDeTeste(t)
	c.criar(t, "ana", `{"titulo":"  Docs da Ana ","texto":" RG e CPF ","atalho":" docs "}`)
	c.criar(t, "gil", `{"titulo":"Endereço","texto":"Rua X","atalho":"end","compartilhada":true}`)
	if st, _ := c.pedir(t, "ana", http.MethodPost, urlRespostas, "", `{"titulo":"x","texto":"y","compartilhada":true}`); st != http.StatusForbidden {
		t.Errorf("atendente criando compartilhada = %d, quero 403", st)
	}
	if got := c.titulos(t, "ana", ""); strings.Join(got, "|") != "Endereço|Docs da Ana" {
		t.Errorf("ana vê %q, quero a compartilhada (mais nova) e a dela, sem espaço nas pontas", got)
	}
	if got := c.titulos(t, "bia", ""); strings.Join(got, "|") != "Endereço" {
		t.Errorf("bia vê %q, quero só a compartilhada", got)
	}
	if got := c.titulos(t, "ana", "?busca=DOC"); strings.Join(got, "|") != "Docs da Ana" {
		t.Errorf("busca DOC = %q, quero só a da Ana", got)
	}
	if got := c.titulos(t, "ana", "?busca=%25"); len(got) != 0 {
		t.Errorf("busca %% = %q, quero nada (sem curinga)", got)
	}
	if got := c.titulos(t, "bruno", ""); len(got) != 0 {
		t.Errorf("outro escritório vê %q, quero nada", got)
	}
}

// Regras 10, 11 e 13: limites com trim, atalho único por dono e entre as compartilhadas, idempotência do POST.
func TestRespostasRapidas_CriarRegras(t *testing.T) {
	c, a := novasRespostasDeTeste(t)
	c.criar(t, "ana", `{"titulo":"Docs","texto":"RG","atalho":"docs"}`)
	casos := []struct {
		token, corpo string
		quero        int
	}{
		{"ana", `{"titulo":"` + strings.Repeat("a", 81) + `","texto":"x"}`, http.StatusUnprocessableEntity},
		{"ana", `{"titulo":"   ","texto":"x"}`, http.StatusUnprocessableEntity},
		{"ana", `{"titulo":"x","texto":"` + strings.Repeat("a", 4097) + `"}`, http.StatusUnprocessableEntity},
		{"ana", `{"titulo":"x","texto":"y","atalho":"` + strings.Repeat("a", 41) + `"}`, http.StatusUnprocessableEntity},
		{"ana", `{"titulo":`, http.StatusBadRequest},
		{"ana", `{"titulo":"Outra","texto":"y","atalho":"DOCS"}`, http.StatusConflict},
		{"bia", `{"titulo":"Docs da Bia","texto":"y","atalho":"docs"}`, http.StatusCreated},
		{"gil", `{"titulo":"Docs do escritório","texto":"y","atalho":"docs","compartilhada":true}`, http.StatusCreated},
		{"gil", `{"titulo":"De novo","texto":"y","atalho":"Docs","compartilhada":true}`, http.StatusConflict},
	}
	for _, cs := range casos {
		if st, r := c.pedir(t, cs.token, http.MethodPost, urlRespostas, "", cs.corpo); st != cs.quero {
			t.Errorf("POST %.60s por %s = %d %v, quero %d", cs.corpo, cs.token, st, r, cs.quero)
		}
	}
	chave := "0190a000-0000-7000-8000-000000000001"
	corpo := `{"titulo":"Prazo","texto":"15 dias"}`
	st1, r1 := c.pedir(t, "ana", http.MethodPost, urlRespostas, chave, corpo)
	st2, r2 := c.pedir(t, "ana", http.MethodPost, urlRespostas, chave, corpo)
	if st1 != http.StatusCreated || st2 != http.StatusCreated || r1["id"] != r2["id"] {
		t.Errorf("mesma chave e corpo = %d %v / %d %v, quero 201 com o mesmo id", st1, r1["id"], st2, r2["id"])
	}
	if st, _ := c.pedir(t, "ana", http.MethodPost, urlRespostas, chave, `{"titulo":"Prazo","texto":"10 dias"}`); st != http.StatusConflict {
		t.Errorf("mesma chave e outro corpo = %d, quero 409", st)
	}
	if st, _ := c.pedir(t, "ana", http.MethodPost, urlRespostas, "nao-uuid", corpo); st != http.StatusBadRequest {
		t.Errorf("Idempotency-Key malformada = %d, quero 400", st)
	}
	var eventos int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'resposta_rapida.criada.v1'
		AND NOT dados ? 'texto' AND NOT dados ? 'titulo'`, a.tenant).Scan(&eventos)
	if err != nil || eventos != 4 {
		t.Errorf("eventos resposta_rapida.criada.v1 = %d (%v), quero 4 sem texto nem título", eventos, err)
	}
}

// Regras 9, 12 e 14: só o dono mexe na pessoal, só gestor/admin na compartilhada; o resto é 404.
func TestRespostasRapidas_EditarEApagar(t *testing.T) {
	c, _ := novasRespostasDeTeste(t)
	daAna := urlRespostas + "/" + c.criar(t, "ana", `{"titulo":"Docs","texto":"RG","atalho":"docs"}`)
	c.criar(t, "ana", `{"titulo":"Prazo","texto":"15 dias","atalho":"prazo"}`)
	comp := urlRespostas + "/" + c.criar(t, "gil", `{"titulo":"Endereço","texto":"Rua X","compartilhada":true}`)
	casos := []struct {
		token, metodo, url, corpo string
		quero                     int
	}{
		{"ana", http.MethodPatch, daAna, `{}`, http.StatusBadRequest},
		{"ana", http.MethodPatch, daAna, `{"titulo":" Docs ","texto":"RG"}`, http.StatusBadRequest},
		{"ana", http.MethodPatch, daAna, `{"titulo":""}`, http.StatusUnprocessableEntity},
		{"ana", http.MethodPatch, daAna, `{"atalho":"PRAZO"}`, http.StatusConflict},
		{"ana", http.MethodPatch, daAna, `{"texto":"RG e CPF"}`, http.StatusOK},
		{"bia", http.MethodPatch, daAna, `{"texto":"outro"}`, http.StatusNotFound},
		{"bruno", http.MethodPatch, daAna, `{"texto":"outro"}`, http.StatusNotFound},
		{"ana", http.MethodPatch, comp, `{"texto":"Rua Y"}`, http.StatusNotFound},
		{"gil", http.MethodPatch, comp, `{"texto":"Rua Y"}`, http.StatusOK},
		{"ana", http.MethodPatch, urlRespostas + "/nao-uuid", `{"texto":"x"}`, http.StatusNotFound},
		{"bia", http.MethodDelete, daAna, "", http.StatusNotFound},
		{"bruno", http.MethodDelete, daAna, "", http.StatusNotFound},
		{"ana", http.MethodDelete, comp, "", http.StatusNotFound},
		{"ana", http.MethodDelete, daAna, "", http.StatusNoContent},
		{"ana", http.MethodDelete, daAna, "", http.StatusNotFound},
		{"gil", http.MethodDelete, comp, "", http.StatusNoContent},
	}
	for _, cs := range casos {
		if st, r := c.pedir(t, cs.token, cs.metodo, cs.url, "", cs.corpo); st != cs.quero {
			t.Errorf("%s %s por %s = %d %v, quero %d", cs.metodo, cs.corpo, cs.token, st, r, cs.quero)
		}
	}
	if got := c.titulos(t, "ana", ""); strings.Join(got, "|") != "Prazo" {
		t.Errorf("depois de apagar, ana vê %q, quero só Prazo", got)
	}
}

// Agente integrado: sem usuário, a lista traz só as compartilhadas.
func TestListarRespostasRapidas_AgenteSoCompartilhadas(t *testing.T) {
	c, a := novasRespostasDeTeste(t)
	c.criar(t, "ana", `{"titulo":"Pessoal","texto":"x"}`)
	c.criar(t, "gil", `{"titulo":"Do escritório","texto":"y","compartilhada":true}`)
	lista, err := ListarRespostasRapidas(t.Context(), c.pool, a.tenant, pgtype.UUID{}, "")
	if err != nil || len(lista) != 1 || lista[0].Titulo != "Do escritório" || !lista[0].JSON().Compartilhada {
		t.Errorf("agente vê %+v (%v), quero só a compartilhada", lista, err)
	}
}
