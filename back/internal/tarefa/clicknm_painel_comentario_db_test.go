package tarefa

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-I2 pelas rotas: a discussão do painel. 401, painel visível (privado de outra pessoa e tenant B = 404),
// menção conferida contra a equipe e aviso na Central, idempotência, cursor e só o autor edita ou apaga (404).

type cenaDiscussao struct {
	h               http.Handler
	pool            *pgxpool.Pool
	e, b            escritorio
	bia             sessao.Identidade
	painel, privado pgtype.UUID
}

func novaCenaDiscussao(t *testing.T) cenaDiscussao {
	t.Helper()
	pool := testebanco.Pool(t)
	q := db.New(pool)
	c := cenaDiscussao{pool: pool, e: novoEscritorio(t, pool), b: novoEscritorio(t, pool)}
	c.bia = atendenteNovo(t, pool, c.e)
	c.painel = novaVisualizacao(t, q, c.e, "Painel", db.CriarVisualizacaoParams{Tipo: "painel"}).ID
	c.privado = novaVisualizacao(t, q, c.e, "Meu", db.CriarVisualizacaoParams{Tipo: "painel", Privada: true}).ID
	s := sessoesFalsas{"ana": {TenantID: c.e.tenant, UsuarioID: c.e.usuario, Papel: sessao.Admin}, "bia": c.bia,
		"b": {TenantID: c.b.tenant, UsuarioID: c.b.usuario, Papel: sessao.Admin}}
	c.h = servidor.New(pool, "teste", RotasClickNMPaineisComentarios(s, pool, equipeDoPool(pool))...)
	return c
}

func (c cenaDiscussao) pedir(t *testing.T, token, metodo, caminho, corpo, chave string) (int, string) {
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
	return w.Code, w.Body.String()
}

func (c cenaDiscussao) caminho(painel pgtype.UUID) string {
	return "/v1/clicknm/visualizacoes/" + painel.String() + "/comentarios"
}

func (c cenaDiscussao) comentar(t *testing.T, token, corpo, chave string) ComentarioPainel {
	t.Helper()
	st, r := c.pedir(t, token, http.MethodPost, c.caminho(c.painel), corpo, chave)
	var com ComentarioPainel
	if st != http.StatusCreated || json.Unmarshal([]byte(r), &com) != nil {
		t.Fatalf("comentar %s: %d %s", corpo, st, r)
	}
	return com
}

func (c cenaDiscussao) listar(t *testing.T, token, query string) []ComentarioPainel {
	t.Helper()
	st, r := c.pedir(t, token, http.MethodGet, c.caminho(c.painel)+query, "", "")
	var l struct{ Itens []ComentarioPainel }
	if st != http.StatusOK || json.Unmarshal([]byte(r), &l) != nil {
		t.Fatalf("listar: %d %s", st, r)
	}
	return l.Itens
}

// avisoAberto é o título do painel_mencao aberto do painel ("" sem aviso).
func (c cenaDiscussao) avisoAberto(t *testing.T) string {
	t.Helper()
	var titulo string
	_ = c.pool.QueryRow(t.Context(), `SELECT titulo FROM avisos WHERE tenant_id = $1 AND tipo = 'painel_mencao'
		AND ref_id = $2 AND status = 'aberto'`, c.e.tenant, c.painel).Scan(&titulo)
	return titulo
}

func TestDiscussaoMencaoAvisaEIdempotencia(t *testing.T) {
	c := novaCenaDiscussao(t)
	chave := "0198a0f0-0000-4000-8000-0000000000aa"
	corpo := `{"texto":"Olhem o prazo","mencionados":["` + c.e.usuario.String() + `"]}`
	um, dois := c.comentar(t, "bia", corpo, chave), c.comentar(t, "bia", corpo, chave)
	if um.ID != dois.ID || um.Autor == nil || um.Autor.Nome != "Bia" || len(um.Mencionados) != 1 || um.VisualizacaoID != c.painel.String() {
		t.Fatalf("mesma chave: %+v %+v", um, dois)
	}
	if l := c.listar(t, "ana", ""); len(l) != 1 {
		t.Fatalf("a chave repetida gravou de novo: %+v", l)
	}
	if a := c.avisoAberto(t); a != "Menção na discussão do painel: Dra. Ana" {
		t.Fatalf("aviso = %q", a)
	}
	vi := c.comentar(t, "ana", `{"texto":"Vi","mencionados":["`+c.bia.UsuarioID.String()+`"]}`, "")
	if a := c.avisoAberto(t); a != "Menção na discussão do painel: Dra. Ana, Bia" {
		t.Errorf("a menção nova apagou a anterior: %q", a)
	}
	if st, _ := c.pedir(t, "ana", http.MethodDelete, "/v1/clicknm/comentarios-painel/"+vi.ID, "", ""); st != http.StatusNoContent {
		t.Fatalf("apagar: %d", st)
	}
	if a := c.avisoAberto(t); a != "Menção na discussão do painel: Dra. Ana" {
		t.Errorf("apagar a menção não refez o aviso: %q", a)
	}
	st, _ := c.pedir(t, "bia", http.MethodPost, c.caminho(c.painel), `{"texto":"Oi","mencionados":["`+c.b.usuario.String()+`"]}`, "")
	if st != http.StatusUnprocessableEntity {
		t.Errorf("mencionado de outro escritório: %d, quero 422", st)
	}
	for corpo, quer := range map[string]int{`{"texto":"  "}`: 422, `{}`: 400, `{"texto":"a","x":1}`: 400} {
		if st, _ := c.pedir(t, "bia", http.MethodPost, c.caminho(c.painel), corpo, ""); st != quer {
			t.Errorf("%s: %d, quero %d", corpo, st, quer)
		}
	}
}

func TestDiscussao401TenantEPainelPrivado(t *testing.T) {
	c := novaCenaDiscussao(t)
	com := c.comentar(t, "bia", `{"texto":"Do A"}`, "")
	editar := "/v1/clicknm/comentarios-painel/" + com.ID
	if st, _ := c.pedir(t, "", http.MethodGet, c.caminho(c.painel), "", ""); st != http.StatusUnauthorized {
		t.Errorf("sem sessão: %d, quero 401", st)
	}
	casos := []struct{ token, metodo, caminho, corpo string }{
		{"b", http.MethodGet, c.caminho(c.painel), ""},
		{"b", http.MethodPost, c.caminho(c.painel), `{"texto":"Invadido"}`},
		{"b", http.MethodPatch, editar, `{"texto":"Invadido"}`},
		{"b", http.MethodDelete, editar, ""},
		{"bia", http.MethodGet, c.caminho(c.privado), ""},
		{"bia", http.MethodPost, c.caminho(c.privado), `{"texto":"Oi"}`},
		{"ana", http.MethodPatch, editar, `{"texto":"Da Ana"}`},
		{"ana", http.MethodDelete, editar, ""},
	}
	for _, k := range casos {
		if st, _ := c.pedir(t, k.token, k.metodo, k.caminho, k.corpo, ""); st != http.StatusNotFound {
			t.Errorf("%s %s %s: %d, quero 404", k.token, k.metodo, k.caminho, st)
		}
	}
	if l := c.listar(t, "ana", ""); len(l) != 1 || l[0].Texto != "Do A" || l[0].EditadoEm != nil {
		t.Fatalf("o comentário mudou: %+v", l)
	}
	if st, _ := c.pedir(t, "ana", http.MethodGet, c.caminho(c.privado), "", ""); st != http.StatusOK {
		t.Errorf("a dona do privado: %d", st)
	}
}

func TestDiscussaoAutorEditaApagaECursor(t *testing.T) {
	c := novaCenaDiscussao(t)
	velho := c.comentar(t, "bia", `{"texto":"Primeiro"}`, "")
	novo := c.comentar(t, "ana", `{"texto":"Segundo"}`, "")
	if l := c.listar(t, "bia", ""); len(l) != 2 || l[0].ID != novo.ID || l[1].ID != velho.ID {
		t.Fatalf("do mais novo ao mais velho: %+v", l)
	}
	if l := c.listar(t, "bia", "?antesDe="+novo.ID); len(l) != 1 || l[0].ID != velho.ID {
		t.Fatalf("cursor: %+v", l)
	}
	st, r := c.pedir(t, "bia", http.MethodPatch, "/v1/clicknm/comentarios-painel/"+velho.ID, `{"texto":"Corrigido"}`, "")
	var ed ComentarioPainel
	if st != http.StatusOK || json.Unmarshal([]byte(r), &ed) != nil || ed.Texto != "Corrigido" || ed.EditadoEm == nil {
		t.Fatalf("editar: %d %s", st, r)
	}
	if st, _ := c.pedir(t, "bia", http.MethodDelete, "/v1/clicknm/comentarios-painel/"+velho.ID, "", ""); st != http.StatusNoContent {
		t.Fatalf("apagar: %d", st)
	}
	if l := c.listar(t, "ana", ""); len(l) != 1 || l[0].ID != novo.ID {
		t.Fatalf("depois de apagar: %+v", l)
	}
}
