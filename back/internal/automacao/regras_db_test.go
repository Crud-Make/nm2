package automacao

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

const semRespostaJSON = `{"nome":"Cobrar quem sumiu","gatilho":"sem_resposta","configGatilho":{"horas":48,"direcao":"do_cliente"},
	"condicoes":[],"acoes":[{"tipo":"deixar_nota","nota":"cobrar"}]}`

func lerRegra(t *testing.T, corpo []byte) regraJSON {
	t.Helper()
	var r regraJSON
	if err := json.Unmarshal(corpo, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRegraNascePausadaEPreservaConfigDoGatilho(t *testing.T) {
	a := novoMotor(t)
	resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", semRespostaJSON)
	r := lerRegra(t, resp.Body.Bytes())
	if resp.Code != http.StatusCreated || r.Ativa {
		t.Fatalf("criar = %d ativa=%v", resp.Code, r.Ativa)
	}
	semConfig := `{"nome":"Cobrar","gatilho":"sem_resposta","condicoes":[],"acoes":[{"tipo":"deixar_nota","nota":"x"}]}`
	resp = a.chamar(t, http.MethodPatch, "/v1/automacoes/"+r.ID, "admin-a", semConfig)
	if g := lerRegra(t, resp.Body.Bytes()); resp.Code != http.StatusOK || g.ConfigGatilho.Horas != 48 || g.ConfigGatilho.Direcao != "do_cliente" {
		t.Fatalf("alterar sem mudar o gatilho perdeu a config: %d %s", resp.Code, resp.Body)
	}
	resp = a.chamar(t, http.MethodPost, "/v1/automacoes/"+r.ID+"/duplicar", "admin-a", "")
	if c := lerRegra(t, resp.Body.Bytes()); resp.Code != http.StatusCreated || c.Nome != "Cobrar (cópia)" || c.Ativa || c.ID == r.ID {
		t.Fatalf("duplicar = %d %s", resp.Code, resp.Body)
	}
}

func TestRegraInvalidaDa422ComAPalavraDoCampo(t *testing.T) {
	a := novoMotor(t)
	casos := map[string]string{
		`{"nome":"x","gatilho":"lead.recebido","condicoes":[{"campo":"canal","operador":"e","valor":" "}],"acoes":[{"tipo":"deixar_nota","nota":"x"}]}`:           "Condição 1",
		`{"nome":"x","gatilho":"lead.recebido","condicoes":[{"campo":"texto_mensagem","operador":"e","valor":"oi"}],"acoes":[{"tipo":"deixar_nota","nota":"x"}]}`: "Condição 1",
		`{"nome":"x","gatilho":"sem_resposta","configGatilho":{"horas":48},"condicoes":[],"acoes":[{"tipo":"deixar_nota","nota":"x"}]}`:                           "Sem resposta",
		`{"nome":"x","gatilho":"mensagem.recebida","configGatilho":{"horas":2},"condicoes":[],"acoes":[{"tipo":"deixar_nota","nota":"x"}]}`:                       "Horas",
	}
	for corpo, palavra := range casos {
		resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", corpo)
		if resp.Code != http.StatusUnprocessableEntity || !strings.Contains(resp.Body.String(), palavra) {
			t.Errorf("%s: %d %s", corpo, resp.Code, resp.Body)
		}
	}
	a.acoes.invalida = &acao.ErrInvalida{Campo: "templateId", Motivo: "escolha o template"}
	resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", semRespostaJSON)
	if resp.Code != http.StatusUnprocessableEntity || !strings.Contains(resp.Body.String(), "Template: ") {
		t.Errorf("ação inválida = %d %s", resp.Code, resp.Body)
	}
	if resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", `{"nome":"x","gatilho":"inventado","acoes":[]}`); resp.Code != http.StatusBadRequest {
		t.Errorf("fora do contrato = %d", resp.Code)
	}
}

func TestRegraSemSessaoEDeOutroEscritorio(t *testing.T) {
	a := novoMotor(t)
	id := a.criar(t, semRespostaJSON).String()
	if resp := a.chamar(t, http.MethodGet, "/v1/automacoes", "", ""); resp.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d", resp.Code)
	}
	if resp := a.chamar(t, http.MethodGet, "/v1/automacoes", "atend-a", ""); resp.Code != http.StatusForbidden {
		t.Errorf("atendente = %d", resp.Code)
	}
	for _, c := range []struct{ metodo, caminho, corpo string }{
		{http.MethodPatch, "/v1/automacoes/" + id, semRespostaJSON},
		{http.MethodPost, "/v1/automacoes/" + id + "/pausar", ""},
		{http.MethodPost, "/v1/automacoes/" + id + "/duplicar", ""},
		{http.MethodDelete, "/v1/automacoes/" + id, ""},
	} {
		if resp := a.chamar(t, c.metodo, c.caminho, "admin-b", c.corpo); resp.Code != http.StatusNotFound {
			t.Errorf("B em %s %s = %d", c.metodo, c.caminho, resp.Code)
		}
	}
	for _, caminho := range []string{"/v1/automacoes", "/v1/automacoes/execucoes"} {
		if resp := a.chamar(t, http.MethodGet, caminho, "admin-b", ""); !strings.Contains(resp.Body.String(), `"itens":[]`) {
			t.Errorf("B vê do A em %s: %s", caminho, resp.Body)
		}
	}
	if a.campo(t, "SELECT ativa::text FROM regras_automacao WHERE id = $1", id) != "true" {
		t.Error("B pausou a regra do A")
	}
	if resp := a.chamar(t, http.MethodPost, "/v1/automacoes/"+id+"/pausar", "admin-a", ""); resp.Code != http.StatusOK {
		t.Fatalf("pausar = %d", resp.Code)
	}
	if n := testebanco.Eventos(t, a.pool, a.tenantA, EventoAlterada); n != 2 { // ligar no criar e pausar aqui
		t.Errorf("%s no barramento = %d, quero 2", EventoAlterada, n)
	}
	if n := testebanco.Eventos(t, a.pool, a.tenantB, EventoAlterada); n != 0 {
		t.Errorf("%s vazou para o B: %d", EventoAlterada, n)
	}
}
