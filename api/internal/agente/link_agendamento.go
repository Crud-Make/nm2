package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// ferramentaLinkAgendamento é o POST /v1/contatos/{id}/link-agendamento do contrato (spec 047, cenário 9).
const ferramentaLinkAgendamento = "gerar_link_agendamento"

var gerarLinkAgendamento = ia.Ferramenta{
	Nome: ferramentaLinkAgendamento,
	Descricao: "Gera o link para o cliente marcar o atendimento sozinho; depois envie a url com responder_cliente " +
		"(vale 3 dias, uso único)",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
}

// gerarLink cria o link do contato da conversa; no ensaio devolve um link de exemplo, sem gravar.
func (t *Turno) gerarLink(ctx context.Context, e *execucao) (ia.Resultado, error) {
	if e.ensaio {
		return emJSON(map[string]string{"url": "https://exemplo.invalid/agendar/ensaio"})
	}
	l, err := t.Agenda.GerarLink(ctx, e.tenant, e.c.ContatoID, e.conv, "ia")
	if errors.Is(err, agenda.ErrSemEndereco) {
		return recusa("O escritório ainda não configurou o endereço da agenda; passe a conversa à equipe."), nil
	}
	if err != nil {
		slog.WarnContext(ctx, "agente: gerar link de agendamento", "erro", err)
		return recusa("Não deu para gerar o link agora; ofereça passar a conversa à equipe."), nil
	}
	return emJSON(map[string]any{"url": l.URL, "expiraEm": l.ExpiraEm})
}
