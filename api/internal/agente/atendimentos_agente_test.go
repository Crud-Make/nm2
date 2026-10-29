package agente

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// Spec 029: a aba Atendimentos e o resumo filtram pelo agente criado que respondeu; outro escritório não vê nada.
func TestAtendimentosPorAgente(t *testing.T) {
	a := novoAmbienteAtendimentos(t)
	criado, err := a.m.Criar(t.Context(), a.tenantA, Cadastro{Nome: "Trabalhista", Assunto: "rescisão", Exemplos: []string{"a", "b", "c"}})
	if err != nil {
		t.Fatal(err)
	}
	agora := time.Now()
	conv, msg := a.novaConversa(t, a.tenantA, "Maria", "fui demitida", agora)
	doCriado := a.turnoGravado(t, a.tenantA, conv, msg, resultadoRespondeu, "", agora, "veto_x")
	_, err = a.pool.Exec(t.Context(), `UPDATE turnos_agente SET versao_id = (SELECT versao_publicada_id FROM agentes WHERE id = $1)
		WHERE id = $2`, criado.ID, doCriado)
	if err != nil {
		t.Fatal(err)
	}
	outra := a.mensagem(t, a.tenantA, conv, "entrada", "", "e o FGTS?", agora.Add(time.Minute))
	a.turnoGravado(t, a.tenantA, conv, outra, resultadoPassou, "pediu advogado", agora.Add(time.Minute))
	filtro := "?agente=" + criado.ID.String()
	if p := a.pagina(t, "atend-a", filtro); len(p.Itens) != 1 || p.Itens[0].ID != doCriado.String() {
		t.Fatalf("lista do agente = %+v", p.Itens)
	}
	if p := a.pagina(t, "atend-a", ""); len(p.Itens) != 2 {
		t.Fatalf("sem filtro = %d itens, quero 2", len(p.Itens))
	}
	if r := a.resumoFiltrado(t, "atend-a", filtro); r.Total != 1 || r.PorResultado["respondeu"] != 1 || len(r.Vetos) != 1 {
		t.Fatalf("resumo do agente = %+v", r)
	}
	if p := a.pagina(t, "admin-b", filtro); len(p.Itens) != 0 {
		t.Fatalf("B viu atendimento do agente do A: %+v", p.Itens)
	}
	if r := a.resumoFiltrado(t, "admin-b", filtro); r.Total != 0 {
		t.Fatalf("resumo do B com agente do A = %+v", r)
	}
	for _, c := range []string{"/v1/atendimentos?agente=x", "/v1/atendimentos/resumo?agente=x"} {
		if r := a.chamar(t, http.MethodGet, c, "atend-a", ""); r.Code != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", c, r.Code)
		}
	}
}

// resumoFiltrado é o resumo da aba com a consulta dada.
func (a ambiente) resumoFiltrado(t *testing.T, cookie, consulta string) resumoJSON {
	t.Helper()
	resp := a.chamar(t, http.MethodGet, "/v1/atendimentos/resumo"+consulta, cookie, "")
	var r resumoJSON
	if resp.Code != http.StatusOK || json.Unmarshal(resp.Body.Bytes(), &r) != nil {
		t.Fatalf("resumo %q = %d %s", consulta, resp.Code, resp.Body)
	}
	return r
}
