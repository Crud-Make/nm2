package controladoria

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// EventoItemBaremaMarcado sai quando o item muda de status, só com ids (sem rótulo nem dado do cliente).
const EventoItemBaremaMarcado = "cliente.item_barema_marcado.v1"

var eventoItemBaremaMarcado = eventos.Declarar(EventoItemBaremaMarcado)

// ErrItemNaoEncontrado vira 404: inexistente, de outro escritório ou de pasta arquivada.
var ErrItemNaoEncontrado = errors.New("item do barema não encontrado")

// MarcarItem põe o item em pendente ou recebido guardando quem marcou (cenário 28). Marcar de novo no mesmo status
// não grava nem publica; o update é condicional, sem ler-decidir-gravar.
func MarcarItem(ctx context.Context, b Transacional, tenantID, usuarioID, id pgtype.UUID, novo string) error {
	mudou := false
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		m, err := q.MarcarItemBarema(ctx, db.MarcarItemBaremaParams{TenantID: tenantID, ID: id, Status: novo, UsuarioID: usuarioID})
		if errors.Is(err, pgx.ErrNoRows) {
			return itemSemMudanca(ctx, q, tenantID, id)
		}
		if err != nil {
			return fmt.Errorf("marcar item do barema: %w", err)
		}
		mudou = true // a chave do evento leva o instante, para o vaivém pendente/recebido publicar cada mudança
		return eventos.Publicar(ctx, tx, tenantID, eventos.Evento{Nome: eventoItemBaremaMarcado, Chave: fmt.Sprintf("%s:%d", id.String(), m.AtualizadoEm.Time.UnixMicro()),
			Dados: eventos.Dados{"clienteId": m.ClienteID.String(), "itemId": id.String(), "status": novo}})
	})
	if err == nil && mudou {
		slog.InfoContext(ctx, EventoItemBaremaMarcado, "tenant_id", tenantID.String(), "item_id", id.String(), "status", novo)
	}
	return err
}

// itemSemMudanca separa o item que já estava no status (nil) do item que não existe no tenant.
func itemSemMudanca(ctx context.Context, q *db.Queries, tenantID, id pgtype.UUID) error {
	existe, err := q.ItemBaremaExiste(ctx, db.ItemBaremaExisteParams{TenantID: tenantID, ID: id})
	switch {
	case err != nil:
		return fmt.Errorf("conferir item do barema: %w", err)
	case !existe:
		return ErrItemNaoEncontrado
	}
	return nil
}

type corpoMarcar struct {
	Status string `json:"status"`
}

func marcarItemHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloItemNaoEncontrado)
			return
		}
		var c corpoMarcar
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, tituloStatusItemInvalido)
			return
		}
		if c.Status != statusPendente && c.Status != statusRecebido {
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloStatusItemInvalido)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		err := MarcarItem(r.Context(), b, quem.TenantID, quem.UsuarioID, ids[0], c.Status)
		switch {
		case errors.Is(err, ErrItemNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloItemNaoEncontrado)
		case err != nil:
			falhar(w, r, "marcar item do barema", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
