package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Spec 031, decisão 13: o agente marca item do barema; roda a mesma regra do PATCH /v1/itens-barema/{id}
// com o tenant da conversa, só para recebido (mudar status não é do agente), então item de outro escritório responde como inexistente.
const (
	ferramentaMarcarItemBarema = "marcar_item_barema"
	baremaNoEnsaio             = "Teste da tela: não há cliente real. Aqui você marcaria o item do barema."
	baremaEntradaRuim          = "Informe o itemId e o status recebido; o agente não volta item para pendente."
	baremaItemSumiu            = "Esse item do barema não existe; a equipe cuida dele."
	baremaMarcado              = "Item do barema marcado."
	baremaFalhou               = "Não deu para marcar o item agora; ofereça passar a conversa à equipe."
)

var marcarItemBarema = ia.Ferramenta{
	Nome: ferramentaMarcarItemBarema,
	Descricao: "Marca um item do barema como recebido quando o cliente entrega o documento na conversa; " +
		"não volta item para pendente",
	Esquema: json.RawMessage(`{"type":"object","required":["itemId","status"],"additionalProperties":false,` +
		`"properties":{"itemId":{"type":"string","format":"uuid"},"status":{"type":"string","enum":["recebido"]}}}`),
}

// chamarBarema executa a ferramenta do barema; os outros nomes seguem para as da consulta.
func (t *Turno) chamarBarema(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	if c.Nome != ferramentaMarcarItemBarema {
		return t.chamarConsulta(ctx, e, c)
	}
	var in struct{ ItemID, Status string }
	var item pgtype.UUID
	if err := json.Unmarshal(c.Entrada, &in); err != nil || item.Scan(in.ItemID) != nil ||
		in.Status != "recebido" {
		return recusa(baremaEntradaRuim), nil
	}
	if e.ensaio {
		return ok(baremaNoEnsaio), nil
	}
	// Sem usuário: quem marcou fica vazio, como o agente não é pessoa da equipe.
	err := controladoria.MarcarItem(ctx, t.Pool, e.tenant, pgtype.UUID{}, item, "recebido")
	switch {
	case err == nil:
		return ok(baremaMarcado), nil
	case errors.Is(err, controladoria.ErrItemNaoEncontrado):
		return recusa(baremaItemSumiu), nil
	}
	slog.WarnContext(ctx, "agente: marcar item do barema", "erro", err)
	return recusa(baremaFalhou), nil
}
