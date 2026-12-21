package historico

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Sem sessão 401, atendente 403, fotografia de outro escritório 404, filtro por idExterno e paginação pela rota; cada
// chamada que passa do papel é auditada.
func TestRotaEventosPermissoesSegurancaEFiltro(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := permDeTesteEscritorio(t, pool), permDeTesteEscritorio(t, pool)
	var aud []Auditoria
	m := permDeTesteModulo(pool, &aud)
	if _, err := m.ValidarPermissoes(t.Context(), a.adm, a.foto, LotePermissoes{IDsExternos: []string{"r1", "r2"},
		Direcao: &DimensaoPermissao{Estado: LiberadaAdmin}}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	for _, r := range m.RotasPermissoes(permValidador{"adm": a.adm, "at": a.at, "admB": b.adm}) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	pedir := pedirEventos(t, mux, a)
	conferirStatusEventos(t, pedir)
	conferirFiltroEPaginas(t, pedir)
	// auditadas: outro tenant (negada), cursor ruim (recusada) e as três do admin.
	if len(aud) != 5 || aud[0].Resultado != "negada" || aud[1].Resultado != "recusada" ||
		aud[2].Ferramenta != "listar_eventos_permissoes_historicas" || aud[2].Resultado != "ok" {
		t.Fatalf("auditorias = %+v", aud)
	}
}

type pedidoEventos func(token, sufixo string) (int, PaginaEventos)

func pedirEventos(t *testing.T, mux *http.ServeMux, a permEscritorio) pedidoEventos {
	t.Helper()
	return func(token, sufixo string) (int, PaginaEventos) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet,
			"/v1/historico/fotografias/"+a.foto.String()+"/permissoes/eventos"+sufixo, nil)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: token, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		var p PaginaEventos
		_ = json.Unmarshal(w.Body.Bytes(), &p)
		return w.Code, p
	}
}

func conferirStatusEventos(t *testing.T, pedir pedidoEventos) {
	t.Helper()
	for _, c := range []struct {
		nome, token, sufixo string
		status              int
	}{
		{"sem sessão", "", "", 401},
		{"atendente", "at", "", 403},
		{"outro tenant", "admB", "", 404},
		{"tamanho fora", "adm", "?tamanho=101", 400},
		{"cursor ruim", "adm", "?cursor=xx", 400},
		{"idExterno vazio", "adm", "?idExterno=", 400},
	} {
		if s, _ := pedir(c.token, c.sufixo); s != c.status {
			t.Errorf("%s: status %d, quero %d", c.nome, s, c.status)
		}
	}
}

func conferirFiltroEPaginas(t *testing.T, pedir pedidoEventos) {
	t.Helper()
	s, p := pedir("adm", "?idExterno=r2")
	if s != 200 || len(p.Itens) != 1 || p.Itens[0].IDExterno != "r2" || p.ProximoCursor != "" {
		t.Fatalf("filtro r2: %d %+v", s, p)
	}
	s, p = pedir("adm", "?tamanho=1")
	if s != 200 || len(p.Itens) != 1 || p.ProximoCursor == "" {
		t.Fatalf("primeira página: %d %+v", s, p)
	}
	s, p2 := pedir("adm", "?tamanho=1&cursor="+p.ProximoCursor)
	if s != 200 || len(p2.Itens) != 1 || p2.Itens[0].ID == p.Itens[0].ID {
		t.Fatalf("segunda página: %d %+v", s, p2)
	}
}
