package acao

import (
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
)

func uuidDe(t *testing.T, s string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := id.Scan(s); err != nil {
		t.Fatal(err)
	}
	return id
}

// A ação de conversa numa execução de tarefa é pulada antes de tocar no banco (o executor sem pool entraria em pânico).
func TestAcaoDeConversaEmAlvoDeTarefaPulada(t *testing.T) {
	e := &Executor{}
	c := Contexto{AlvoTipo: gatilho.AlvoTarefa, TarefaID: uuidDe(t, "019a0000-0000-7000-8000-000000000003")}
	for _, tipo := range []string{MandarMensagem, PorEtiqueta, DeixarNota, PassarHumano} {
		r, err := e.Executar(t.Context(), c, Config{Tipo: tipo})
		if err != nil || r != (Resultado{Status: Pulada, Motivo: MotivoSoDeConversa}) {
			t.Errorf("%s em tarefa = %+v (%v)", tipo, r, err)
		}
	}
	if motivoDoAlvo(c, AvisarSistema) != "" || motivoDoAlvo(Contexto{}, DeixarNota) != "" {
		t.Error("avisar_sistema roda nos dois alvos e o contexto sem alvo é de conversa")
	}
}

// O corpo do avisar_sistema de conversa fica byte a byte igual ao de antes da spec 055; o de tarefa leva tarefaId.
func TestAvisoDeConversaIdenticoEDeTarefaComTarefaID(t *testing.T) {
	c := Contexto{
		RegraID: uuidDe(t, "019a0000-0000-7000-8000-000000000001"), ConversaID: uuidDe(t, "019a0000-0000-7000-8000-000000000002"),
		RegraNome: "Boas-vindas",
	}
	antes, err := json.Marshal(map[string]any{"regraId": c.RegraID.String(), "regraNome": c.RegraNome, "conversaId": c.ConversaID.String()})
	if err != nil {
		t.Fatal(err)
	}
	for _, alvo := range []gatilho.Alvo{"", gatilho.AlvoConversa} {
		c.AlvoTipo = alvo
		if agora, err := json.Marshal(dadosDoAviso(c)); err != nil || string(agora) != string(antes) {
			t.Errorf("alvo %q: %s (%v), quero %s", alvo, agora, err, antes)
		}
	}
	c.AlvoTipo, c.TarefaID = gatilho.AlvoTarefa, uuidDe(t, "019a0000-0000-7000-8000-000000000003")
	corpo, err := json.Marshal(dadosDoAviso(c))
	quero := `{"regraId":"019a0000-0000-7000-8000-000000000001","regraNome":"Boas-vindas","tarefaId":"019a0000-0000-7000-8000-000000000003"}`
	if err != nil || string(corpo) != quero {
		t.Errorf("tarefa = %s (%v)", corpo, err)
	}
}
