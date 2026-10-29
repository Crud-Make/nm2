package agente

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 021, cenário 4: promessa de verificar com a equipe sem consulta aberta é vetada; com consulta, passa (cenário 9).
func TestPromessaSemConsulta(t *testing.T) {
	casos := map[string]struct {
		texto       string
		temConsulta bool
		vetado      bool
	}{
		"verifica com o advogado":  {"Vou verificar com o advogado e já te falo.", false, true},
		"confirma com a equipe":    {"Vamos confirmar isso com a equipe.", false, true},
		"pergunta à doutora":       {"Vou perguntar à doutora sobre o seu caso.", false, true},
		"equipe vai analisar":      {"A equipe vai analisar o seu pedido.", false, true},
		"acento e maiúscula":       {"VOU CONSULTAR O ESCRITÓRIO.", false, true},
		"com consulta aberta":      {"Vou verificar com o advogado e já te falo.", true, false},
		"sem promessa":             {"O advogado atende às segundas.", false, false},
		"cliente fala com ele":     {"Você pode falar com o advogado na reunião.", false, false},
		"verifica sem equipe":      {"Vou verificar o horário na agenda.", false, false},
		"equipe longe da promessa": {"Vou ver o seu cadastro, que a equipe atualizou ontem.", false, false},
	}
	for nome, c := range casos {
		v := promessaSemConsulta(Rascunho{Texto: c.texto, TemConsulta: c.temConsulta})
		if (v != nil) != c.vetado {
			t.Errorf("%s: veto = %v, quero vetado=%v", nome, v, c.vetado)
		}
		if v != nil && v.Codigo != VetoConsulta {
			t.Errorf("%s: código = %s", nome, v.Codigo)
		}
	}
}

// Cenário 8: aguardando o cliente, o contexto leva o id, o que a equipe pediu e a ferramenta a chamar.
func TestBlocoDaConsulta(t *testing.T) {
	id := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	e := &execucao{consulta: &Consulta{ID: id, Status: ConsultaAguardandoCliente, Titulo: "Remarcar", Falta: "Pode sexta?",
		Eventos: []EventoConsulta{{Tipo: EventoAberta}, {Tipo: EventoRespondida, Acao: "preciso_do_cliente", Texto: "Qual horário?"}}}}
	b := blocoDaConsulta(e)
	for _, quero := range []string{id.String(), "Remarcar", "Qual horário?", "atualizar_consulta", "fechar_consulta"} {
		if !strings.Contains(b, quero) {
			t.Errorf("bloco sem %q:\n%s", quero, b)
		}
	}
	if blocoDaConsulta(&execucao{}) != "" {
		t.Error("sem consulta, o bloco deve ser vazio")
	}
}
