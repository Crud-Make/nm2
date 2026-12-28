package historico

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type validadorFixo struct{ quem sessao.Identidade }

func (v validadorFixo) Validar(context.Context, []byte) (sessao.Identidade, error) {
	return v.quem, nil
}

func chamarConsulta(t *testing.T, a *ambienteConsulta, quem sessao.Identidade, metodo, caminho, corpo string, cookie bool) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	for _, r := range a.m.RotasRegistros(validadorFixo{quem}) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	req := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	if cookie {
		req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "token", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func TestRotasRegistros(t *testing.T) {
	a := novoAmbiente(t, 20)
	corpo := `{"entidade":"clickup_tarefa","agruparPor":"responsavel"}`
	if w := chamarConsulta(t, a, a.admin(), http.MethodPost, "/v1/historico/registros/contagem", corpo, false); w.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão: %d", w.Code)
	}
	w := chamarConsulta(t, a, a.admin(), http.MethodPost, "/v1/historico/registros/contagem", corpo, true)
	var cont Contagem
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &cont) != nil || cont.Total != 20 || !cont.MultiValor {
		t.Fatalf("contagem: %d %s", w.Code, w.Body)
	}
	if au := a.auditorias[len(a.auditorias)-1]; au.Origem != "http" || au.Resultado != "ok" || au.Total == nil || *au.Total != 20 {
		t.Fatalf("auditoria: %+v", au)
	}
	w = chamarConsulta(t, a, a.equipe(), http.MethodPost, "/v1/historico/registros/lista", `{"entidade":"clickup_tarefa","filtros":{"espacos":["comer"]}}`, true)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"campo":"espacos"`) {
		t.Fatalf("ambíguo: %d %s", w.Code, w.Body)
	}
	w = chamarConsulta(t, a, a.admin(), http.MethodPost, "/v1/historico/registros/lista", `{"entidade":"clickup_tarefa","cursor":"xyz"}`, true)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("cursor adulterado: %d", w.Code)
	}
	w = chamarConsulta(t, a, a.admin(), http.MethodGet, "/v1/historico/registros/valores-dos-filtros?entidade=clickup_tarefa", "", true)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"responsaveis"`) {
		t.Fatalf("valores: %d %s", w.Code, w.Body)
	}
	conferirDesligada(t, a, corpo)
}

// conferirDesligada: com a chave do Caco desligada, as três rotas de consulta respondem 404.
func conferirDesligada(t *testing.T, a *ambienteConsulta, corpo string) {
	t.Helper()
	a.ligada = false
	for _, r := range [][3]string{{http.MethodPost, "/v1/historico/registros/contagem", corpo},
		{http.MethodPost, "/v1/historico/registros/lista", corpo},
		{http.MethodGet, "/v1/historico/registros/valores-dos-filtros?entidade=clickup_tarefa", ""}} {
		if w := chamarConsulta(t, a, a.admin(), r[0], r[1], r[2], true); w.Code != http.StatusNotFound {
			t.Fatalf("desligada %s: %d", r[1], w.Code)
		}
	}
}

func TestAmbiguoSoComCandidatosPermitidos(t *testing.T) {
	a := novoAmbiente(t, 20)
	_, err := a.m.Contar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa, Filtros: Filtros{Listas: []string{"prazo"}}})
	amb, ok := errors.AsType[ErrFiltroAmbiguo](err)
	if !ok || amb.Campo != "listas" || len(amb.Candidatos) == 0 {
		t.Fatalf("esperado ambíguo com candidatos: %v", err)
	}
	permitidos := permitidosDe(a.visiveisAEquipe())["listas"]
	for _, c := range amb.Candidatos {
		if !strings.Contains(strings.Join(permitidos, "|"), c) {
			t.Fatalf("candidato fora do permitido: %s", c)
		}
	}
}

// Base atual sem área identificada é só do admin: a rota recusa com 403 e nenhum número, nunca "0 tarefas".
func TestRotaBaseAtualRestritaDa403(t *testing.T) {
	a := novoAmbiente(t, 2)
	a.m.fontes.TarefasAtuais = func(context.Context, sessao.Identidade) ([]RegistroAtual, error) {
		return []RegistroAtual{{IDExterno: "hoje1", Titulo: "Tarefa de hoje"}}, nil
	}
	corpo := `{"entidade":"clickup_tarefa","base":"atual"}`
	w := chamarConsulta(t, a, a.equipe(), http.MethodPost, "/v1/historico/registros/contagem", corpo, true)
	if w.Code != http.StatusForbidden || strings.Contains(w.Body.String(), `"total"`) {
		t.Fatalf("equipe na base atual: %d %s", w.Code, w.Body)
	}
	if au := a.auditorias[len(a.auditorias)-1]; au.Resultado != "negada" {
		t.Fatalf("auditoria: %+v", au)
	}
	if w := chamarConsulta(t, a, a.admin(), http.MethodPost, "/v1/historico/registros/contagem", corpo, true); w.Code != http.StatusOK {
		t.Fatalf("admin na base atual: %d %s", w.Code, w.Body)
	}
}

// Com todas as tarefas de hoje de cliente travado, a equipe recebe a mesma recusa, não "0" (auditoria da Fase 2
// complementar: tirar a trava antes da área esvaziava a lista e a contagem saía zero).
func TestRotaBaseAtualTodaTravadaNaoDaZero(t *testing.T) {
	a := novoAmbiente(t, 2)
	a.travado = []pgtype.UUID{a.c2}
	a.m.fontes.TarefasAtuais = func(context.Context, sessao.Identidade) ([]RegistroAtual, error) {
		return []RegistroAtual{{IDExterno: "hoje1", Titulo: "Tarefa de hoje", ClienteID: a.c2}}, nil
	}
	corpo := `{"entidade":"clickup_tarefa","base":"atual"}`
	w := chamarConsulta(t, a, a.equipe(), http.MethodPost, "/v1/historico/registros/contagem", corpo, true)
	if w.Code != http.StatusForbidden || strings.Contains(w.Body.String(), `"total"`) {
		t.Fatalf("equipe na base atual toda travada: %d %s", w.Code, w.Body)
	}
}

// O sha256 do arquivo original inteiro só vai ao admin, na contagem e na listagem (Thiago, 20/12/2026: MD5 e SHA256
// com acesso restrito); a equipe recebe a fotografia sem o hash.
func TestRotaSha256DoArquivoSoParaAdmin(t *testing.T) {
	a := novoAmbiente(t, 2)
	for _, rota := range []struct{ metodo, caminho, corpo string }{
		{http.MethodPost, "/v1/historico/registros/contagem", `{"entidade":"clickup_tarefa"}`},
		{http.MethodPost, "/v1/historico/registros/lista", `{"entidade":"clickup_tarefa"}`},
	} {
		w := chamarConsulta(t, a, a.equipe(), rota.metodo, rota.caminho, rota.corpo, true)
		if w.Code != http.StatusOK || strings.Contains(w.Body.String(), `"sha256"`) {
			t.Fatalf("equipe %s: %d %s", rota.caminho, w.Code, w.Body)
		}
		w = chamarConsulta(t, a, a.admin(), rota.metodo, rota.caminho, rota.corpo, true)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"sha256":"`) {
			t.Fatalf("admin %s: %d %s", rota.caminho, w.Code, w.Body)
		}
	}
}
