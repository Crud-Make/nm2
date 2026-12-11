package minutas

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// A sigilosa não vai à web: o plano e o relatório são as duas chamadas; B não vê; anexar à minuta exige concluída.
func TestPesquisaProfunda_IsolaTenantEAnexaConcluida(t *testing.T) {
	e := novoAmbiente(t, iateste.Texto("Qual o prazo?\nCabe multa?"), iateste.Texto("Resumo: sem fonte encontrada."))
	if r := e.chamar(t, http.MethodGet, "/v1/pesquisas-profundas", "", ""); r.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d", r.Code)
	}
	corpo := `{"pergunta":"prazo de cobrança de aluguel","sigilosa":true,"chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c99"}`
	r := e.chamar(t, http.MethodPost, "/v1/pesquisas-profundas", "sessao-a", corpo)
	if r.Code != http.StatusAccepted {
		t.Fatalf("pedir = %d %s", r.Code, r.Body)
	}
	var p PesquisaProfunda
	_ = json.Unmarshal(r.Body.Bytes(), &p)
	if r := e.chamar(t, http.MethodGet, "/v1/pesquisas-profundas/"+p.ID, "sessao-b", ""); r.Code != http.StatusNotFound {
		t.Fatalf("B viu a pesquisa de A: %d", r.Code)
	}
	if r := pedirComPesquisa(t, e, p.ID, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c01"); r.Code != http.StatusConflict {
		t.Fatalf("anexar em andamento = %d %s", r.Code, r.Body)
	}
	var id pgtype.UUID
	_ = id.Scan(p.ID)
	if err := e.m.Pesquisar(t.Context(), e.a.tenant, id); err != nil {
		t.Fatal(err)
	}
	r = e.chamar(t, http.MethodGet, "/v1/pesquisas-profundas/"+p.ID, "sessao-a", "")
	_ = json.Unmarshal(r.Body.Bytes(), &p)
	if p.Estado != PesquisaConcluida || len(p.Plano) != 2 || p.PassosFeitos != 2 || !strings.HasPrefix(p.Relatorio, "Resumo:") {
		t.Fatalf("pesquisa = %+v", p)
	}
	if r := pedirComPesquisa(t, e, p.ID, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c02"); r.Code != http.StatusAccepted {
		t.Fatalf("anexar concluída = %d %s", r.Code, r.Body)
	}
}

func pedirComPesquisa(t *testing.T, e ambiente, pesquisaID, chave string) *httptest.ResponseRecorder {
	t.Helper()
	corpo, _ := json.Marshal(map[string]any{"contatoId": e.a.contato.String(), "titulo": "Petição", "instrucao": "Cobrança",
		"documentoIds": []string{}, "chaveIdempotencia": chave, "pesquisaId": pesquisaID})
	return e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", string(corpo))
}
