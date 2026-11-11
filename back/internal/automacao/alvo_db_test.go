package automacao

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
)

// A regra sem OU fica no jsonb como a lista plana que veio; a de conversa volta com alvoTipo e escopo vazio.
func TestRegraSemOuGravaListaPlanaEDevolveAlvo(t *testing.T) {
	a := novoMotor(t)
	id := a.criar(t, recebidaJSON)
	plana := `[{"campo":"texto_mensagem","operador":"contem","valor":"ORÇAMENTO"},{"campo":"etiquetas","operador":"e","valor":"VIP"}]`
	if igual := a.campo(t, "SELECT (condicoes = $2::jsonb)::text FROM regras_automacao WHERE id = $1", id, plana); igual != "true" {
		t.Errorf("condições gravadas = %s", a.campo(t, "SELECT condicoes::text FROM regras_automacao WHERE id = $1", id))
	}
	if g := a.campo(t, "SELECT alvo_tipo || ' ' || escopo::text FROM regras_automacao WHERE id = $1", id); g != "conversa {}" {
		t.Errorf("alvo e escopo = %s", g)
	}
	resp := a.chamar(t, http.MethodPost, "/v1/automacoes/"+id.String()+"/duplicar", "admin-a", "")
	if r := lerRegra(t, resp.Body.Bytes()); resp.Code != http.StatusCreated || r.AlvoTipo != "conversa" || len(r.Condicoes) != 2 {
		t.Errorf("duplicar = %d %s", resp.Code, resp.Body)
	}
}

// O grupo {ou} casa por uma das condições e volta na resposta como veio.
func TestRegraComGrupoOuDispara(t *testing.T) {
	a := novoMotor(t)
	corpo := `{"nome":"Orçamento ou preço","gatilho":"mensagem.recebida","condicoes":[
		{"ou":[{"campo":"texto_mensagem","operador":"contem","valor":"orçamento"},{"campo":"texto_mensagem","operador":"contem","valor":"preço"}]},
		{"campo":"etiquetas","operador":"e","valor":"VIP"}],"acoes":[{"tipo":"deixar_nota","nota":"x"}]}`
	regra := a.criar(t, corpo)
	resp := a.chamar(t, http.MethodGet, "/v1/automacoes", "admin-a", "")
	if !strings.Contains(resp.Body.String(), `"condicoes":[{"ou":[{"campo":"texto_mensagem"`) {
		t.Errorf("grupo na listagem: %s", resp.Body)
	}
	a.emitir(t, gatilho.MensagemRecebida, a.recebida(t, "bom dia"))
	a.emitir(t, gatilho.MensagemRecebida, a.recebida(t, "qual o preço?"))
	if n := len(a.execucoes(t, regra)); n != 1 {
		t.Errorf("execuções = %d, quero 1 (só a do preço)", n)
	}
	if _, err := a.m.executar(t.Context(), a.tenantA, a.execucoes(t, regra)[0], a.meioDia); err != nil {
		t.Fatal(err)
	}
	resp = a.chamar(t, http.MethodGet, "/v1/automacoes/execucoes", "admin-a", "")
	if !strings.Contains(resp.Body.String(), `"alvoTipo":"conversa"`) || strings.Contains(resp.Body.String(), "tarefaId") {
		t.Errorf("atividade = %s", resp.Body)
	}
}

// Gatilho sem motor e escopo em regra de conversa são 422; grupo vazio também.
func TestRegraGatilhoDesconhecidoEEscopoDeConversa422(t *testing.T) {
	a := novoMotor(t)
	nota := `"acoes":[{"tipo":"deixar_nota","nota":"x"}]`
	casos := map[string]string{
		`{"nome":"x","gatilho":"tarefa.inventada","condicoes":[],` + nota + `}`:                                       "Gatilho desconhecido",
		`{"nome":"x","gatilho":"lead.recebido","escopo":{"aplicaA":"ambas"},"condicoes":[],` + nota + `}`:             "escopo",
		`{"nome":"x","gatilho":"lead.recebido","condicoes":[{"ou":[]}],` + nota + `}`:                                 "Condição 1",
		`{"nome":"x","gatilho":"lead.recebido","condicoes":[{"ou":[{"campo":"canal","operador":"e"}]}],` + nota + `}`: "Condição 1",
	}
	for corpo, palavra := range casos {
		resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", corpo)
		if resp.Code != http.StatusUnprocessableEntity || !strings.Contains(resp.Body.String(), palavra) {
			t.Errorf("%s: %d %s", corpo, resp.Code, resp.Body)
		}
	}
	if n := a.campo(t, "SELECT count(*)::text FROM regras_automacao WHERE tenant_id = $1", a.tenantA); n != "0" {
		t.Errorf("regras gravadas = %s", n)
	}
}
