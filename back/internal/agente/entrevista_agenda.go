package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/recrutamento"
)

// Ferramentas da spec 048 parte c (x-agente): o agente agenda e convida; o convite é sempre o template aprovado.
const (
	ferramentaAgendarEntrevista  = "agendar_entrevista"
	ferramentaConvidarEntrevista = "convidar_para_entrevista"
)

var agendarEntrevista = ia.Ferramenta{
	Nome:      ferramentaAgendarEntrevista,
	Descricao: "Marca a entrevista do candidato que é o contato da conversa, registrado, no horário combinado, com o link da reunião (https)",
	Esquema: json.RawMessage(`{"type":"object","required":["inicio","fim","linkReuniao"],"additionalProperties":false,` +
		`"properties":{"inicio":{"type":"string","format":"date-time"},"fim":{"type":"string","format":"date-time"},` +
		`"linkReuniao":{"type":"string","maxLength":500,"pattern":"^https://"}}}`),
}

var convidarEntrevista = ia.Ferramenta{
	Nome:      ferramentaConvidarEntrevista,
	Descricao: "Envia ao candidato que é o contato da conversa o convite da última entrevista agendada pelo template aprovado (nunca texto livre)",
	Esquema: json.RawMessage(`{"type":"object","required":["template"],"additionalProperties":false,` +
		`"properties":{"template":{"type":"string","maxLength":512}}}`),
}

// semCandidato é a recusa quando o contato da conversa não é candidato: o agente não age sobre outra pessoa.
const semCandidato = "Quem fala nesta conversa não é candidato cadastrado; só dá para agendar ou convidar o próprio contato."

// chamarEntrevistaAgenda age só sobre o candidato cujo WhatsApp é o do contato da conversa; no ensaio não grava nem envia.
func (t *Turno) chamarEntrevistaAgenda(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	if t.Recrutamento == nil {
		return recusa("Recrutamento indisponível agora."), nil
	}
	dono, err := t.Recrutamento.CandidatoDoWhatsapp(ctx, e.tenant, e.c.ContatoWhatsapp)
	if errors.Is(err, recrutamento.ErrNaoEncontrado) {
		return recusa(semCandidato), nil
	}
	if err != nil {
		slog.WarnContext(ctx, "agente: candidato da conversa", "erro", err)
		return recusa("Não deu para ler o candidato agora."), nil
	}
	if c.Nome == ferramentaConvidarEntrevista {
		return t.convidarEntrevista(ctx, e, dono.EntrevistaID, c.Entrada)
	}
	var in recrutamento.NovaEntrevista
	if json.Unmarshal(c.Entrada, &in) != nil {
		return recusa("Informe o início, o fim e o link https da reunião."), nil
	}
	if e.ensaio {
		return emJSON(map[string]string{"situacao": "agendada no ensaio"})
	}
	// Sem usuário: criado_por fica vazio, que é o agente.
	ent, err := t.Recrutamento.Agendar(ctx, sessao.Identidade{TenantID: e.tenant}, dono.CandidatoID, in)
	switch {
	case errors.Is(err, recrutamento.ErrNaoEncontrado):
		return recusa(semCandidato), nil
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

func (t *Turno) convidarEntrevista(ctx context.Context, e *execucao, id pgtype.UUID, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ Template string }
	if json.Unmarshal(entrada, &in) != nil {
		return recusa("Informe o template."), nil
	}
	if !id.Valid {
		return recusa("O candidato desta conversa ainda não tem entrevista agendada."), nil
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
