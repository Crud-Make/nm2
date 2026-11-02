package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Spec 045 (Thiago, 02/11/2026): ver_tarefa lê uma tarefa do escritório da conversa; de outro escritório não volta.
const ferramentaVerTarefa = "ver_tarefa"

var verTarefa = ia.Ferramenta{
	Nome: ferramentaVerTarefa, Descricao: "Lê uma tarefa do escritório pelo id",
	Esquema: json.RawMessage(`{"type":"object","required":["id"],"additionalProperties":false,` +
		`"properties":{"id":{"type":"string","format":"uuid"}}}`),
}

// chamarTarefa é o elo das tarefas na cadeia de ferramentas; o resto segue para a audiência.
func (t *Turno) chamarTarefa(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	if c.Nome == ferramentaVerTarefa {
		return t.lerTarefa(ctx, e, c.Entrada)
	}
	return t.chamarAudiencia(ctx, e, c)
}

// lerTarefa usa o tenant da conversa: o id de outro escritório responde como inexistente.
func (t *Turno) lerTarefa(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ ID string }
	var id pgtype.UUID
	if err := json.Unmarshal(entrada, &in); err != nil || id.Scan(in.ID) != nil {
		return recusa("Informe o id da tarefa."), nil
	}
	tf, err := tarefa.Ver(ctx, t.Pool, e.tenant, id)
	if errors.Is(err, tarefa.ErrNaoEncontrada) {
		return recusa("Tarefa não encontrada."), nil
	}
	if err != nil {
		slog.WarnContext(ctx, "agente: ver tarefa", "erro", err)
		return recusa("Não deu para ler a tarefa agora."), nil
	}
	return emJSON(tf)
}
