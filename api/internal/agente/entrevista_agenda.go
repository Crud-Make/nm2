package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
)

// Ferramentas da spec 048 parte c (x-agente): o agente agenda e convida; o convite é sempre o template aprovado.
const (
	ferramentaAgendarEntrevista  = "agendar_entrevista"
	ferramentaConvidarEntrevista = "convidar_para_entrevista"
)

var agendarEntrevista = ia.Ferramenta{
	Nome:      ferramentaAgendarEntrevista,
	Descricao: "Marca a entrevista do candidato registrado no horário combinado, com o link da reunião (https)",
	Esquema: json.RawMessage(`{"type":"object","required":["candidatoId","inicio","fim","linkReuniao"],"additionalProperties":false,` +
		`"properties":{"candidatoId":{"type":"string","format":"uuid"},"inicio":{"type":"string","format":"date-time"},` +
		`"fim":{"type":"string","format":"date-time"},"linkReuniao":{"type":"string","maxLength":500,"pattern":"^https://"}}}`),
}

var convidarEntrevista = ia.Ferramenta{
	Nome:      ferramentaConvidarEntrevista,
	Descricao: "Envia ao candidato o convite da entrevista agendada pelo template aprovado (nunca texto livre)",
	Esquema: json.RawMessage(`{"type":"object","required":["entrevistaId","template"],"additionalProperties":false,` +
		`"properties":{"entrevistaId":{"type":"string","format":"uuid"},"template":{"type":"string","maxLength":512}}}`),
}

// chamarEntrevistaAgenda usa o tenant da conversa; no ensaio não grava nem envia.
func (t *Turno) chamarEntrevistaAgenda(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	if t.Recrutamento == nil {
		return recusa("Recrutamento indisponível agora."), nil
	}
	if c.Nome == ferramentaConvidarEntrevista {
		return t.convidarEntrevista(ctx, e, c.Entrada)
	}
	var in struct {
		CandidatoID string `json:"candidatoId"`
		recrutamento.NovaEntrevista
	}
	var id pgtype.UUID
	if json.Unmarshal(c.Entrada, &in) != nil || id.Scan(in.CandidatoID) != nil {
		return recusa("Informe o candidato, o início, o fim e o link https da reunião."), nil
	}
	if e.ensaio {
		return emJSON(map[string]string{"situacao": "agendada no ensaio"})
	}
	// Sem usuário: criado_por fica vazio, que é o agente.
	ent, err := t.Recrutamento.Agendar(ctx, sessao.Identidade{TenantID: e.tenant}, id, in.NovaEntrevista)
	switch {
	case errors.Is(err, recrutamento.ErrNaoEncontrado):
		return recusa("Candidato não encontrado."), nil
	case errors.Is(err, recrutamento.ErrConflito):
		return recusa("Só dá para agendar candidato registrado."), nil
	case errors.Is(err, recrutamento.ErrInvalido):
		return recusa("Horário inválido (o fim vem depois do início) ou link sem https."), nil
	case err != nil:
		slog.WarnContext(ctx, "agente: agendar entrevista", "erro", err)
		return recusa("Não deu para agendar agora."), nil
	}
	return emJSON(ent)
}

func (t *Turno) convidarEntrevista(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ EntrevistaID, Template string }
	var id pgtype.UUID
	if json.Unmarshal(entrada, &in) != nil || id.Scan(in.EntrevistaID) != nil {
		return recusa("Informe a entrevista e o template."), nil
	}
	if e.ensaio {
		return emJSON(map[string]string{"situacao": "na_fila"})
	}
	cv, err := t.Recrutamento.Convidar(ctx, e.tenant, id, in.Template)
	switch {
	case errors.Is(err, recrutamento.ErrNaoEncontrado):
		return recusa("Entrevista não encontrada."), nil
	case errors.Is(err, recrutamento.ErrSemTemplate):
		return recusa(recrutamento.OrientacaoTemplate), nil
	case errors.Is(err, recrutamento.ErrInvalido):
		return recusa("Informe o nome do template."), nil
	case err != nil:
		slog.WarnContext(ctx, "agente: convidar para entrevista", "erro", err)
		return recusa("Não deu para enviar o convite agora."), nil
	}
	return emJSON(cv)
}
