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
		"verifica com o advogado":   {"Vou verificar com o advogado e já te falo.", false, true},
		"confirma com a equipe":     {"Vamos confirmar isso com a equipe.", false, true},
		"pergunta à doutora":        {"Vou perguntar à doutora sobre o seu caso.", false, true},
		"equipe vai analisar":       {"A equipe vai analisar o seu pedido.", false, true},
		"acento e maiúscula":        {"VOU CONSULTAR A DOUTORA.", false, true},
		"repassa para a equipe":     {"Vou repassar isso para a equipe.", false, true},
		"conversa sobre escritório": {"Vamos conversar sobre o escritório.", false, false},
		"escritório mais perto":     {"Vou ver o escritório mais perto de você.", false, false},
		"encaminha o advogado":      {"Vou encaminhar o advogado para você.", false, false},
		"com consulta aberta":       {"Vou verificar com o advogado e já te falo.", true, false},
		"sem promessa":              {"O advogado atende às segundas.", false, false},
		"cliente fala com ele":      {"Você pode falar com o advogado na reunião.", false, false},
		"verifica sem equipe":       {"Vou verificar o horário na agenda.", false, false},
		"equipe longe da promessa":  {"Vou ver o seu cadastro, que a equipe atualizou ontem.", false, false},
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

// Cenário 2: consulta esperando a equipe libera "te retorno" sem prazo; com dia ou hora, a promessa segue vetada.
func TestPromessaDeRetornoComConsulta(t *testing.T) {
	casos := map[string]struct {
		texto  string
		vetado bool
	}{
		"te ligo com hora":      {"Te ligo amanhã às 10h.", true},
		"falo amanhã":           {"Falo com você amanhã.", true},
		"contato na segunda":    {"Entro em contato na segunda.", true},
		"data":                  {"Te retorno dia 03/11.", true},
		"confirmar e retornar":  {"Vou confirmar e te retorno.", false},
		"bom dia não é prazo":   {"Bom dia! Vou confirmar e te retorno.", false},
		"boa tarde não é prazo": {"Boa tarde! Vou confirmar e te retorno.", false},
		"mais tarde":            {"Te ligo mais tarde.", true},
		"à noite":               {"Te chamo à noite.", true},
		"daqui a pouco":         {"Te retorno daqui a pouco.", true},
	}
	for nome, c := range casos {
		v := promessaSemRetorno(Rascunho{Texto: c.texto, TemConsulta: true, ConsultaEsperandoEquipe: true})
		if (v != nil) != c.vetado {
			t.Errorf("%s: veto = %v, quero vetado=%v", nome, v, c.vetado)
		}
	}
	if promessaSemRetorno(Rascunho{Texto: "Vou confirmar e te retorno.", TemConsulta: true}) == nil {
		t.Error("esperando o cliente, a promessa de retorno sem agendar segue vetada")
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
