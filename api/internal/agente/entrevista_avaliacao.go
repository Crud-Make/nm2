package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
)

// Ferramenta de POST /v1/entrevistas/{id}/avaliacao (spec 048 parte b, x-agente). A avaliação é sugestão:
// aprovar ou rejeitar o candidato continua com a pessoa.
const ferramentaAvaliarEntrevista = "avaliar_entrevista"

var avaliarEntrevista = ia.Ferramenta{
	Nome:      ferramentaAvaliarEntrevista,
	Descricao: "Pede à IA a avaliação da entrevista transcrita e devolve as notas e a recomendação para a equipe decidir",
	Esquema: json.RawMessage(`{"type":"object","required":["id"],"additionalProperties":false,` +
		`"properties":{"id":{"type":"string","format":"uuid","description":"id da entrevista"}}}`),
}

// chamarAvaliacao usa o tenant da conversa: entrevista de outro escritório responde como inexistente; no ensaio não grava.
func (t *Turno) chamarAvaliacao(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	if t.Recrutamento == nil {
		return recusa("Recrutamento indisponível agora."), nil
	}
	var in struct{ ID string }
	var id pgtype.UUID
	if json.Unmarshal(entrada, &in) != nil || id.Scan(in.ID) != nil {
		return recusa("Entrevista não encontrada."), nil
	}
	if e.ensaio {
		return emJSON(map[string]string{"situacaoAvaliacao": "pendente"})
	}
	v, err := t.Recrutamento.PedirAvaliacao(ctx, e.tenant, id)
	if _, ok := errors.AsType[*recrutamento.ErrLimite](err); ok {
		return recusa("O limite de avaliações da hora acabou; tente mais tarde."), nil
	}
	switch {
	case errors.Is(err, recrutamento.ErrNaoEncontrado):
		return recusa("Entrevista não encontrada."), nil
	case errors.Is(err, recrutamento.ErrConflito):
		return recusa("A entrevista ainda não tem transcrição gravada."), nil
	case err != nil:
		slog.WarnContext(ctx, "agente: avaliar entrevista", "erro", err)
		return recusa("Não deu para pedir a avaliação agora."), nil
	}
	return emJSON(v)
}
