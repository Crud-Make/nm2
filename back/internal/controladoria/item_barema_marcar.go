package controladoria

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// MarcarItem troca o item entre pendente e recebido guardando quem marcou (cenário 28).
// item_barema_recebido sai só quando o item passa a recebido; repetir o status ou voltar a pendente não publica.
func MarcarItem(ctx context.Context, b Transacional, tenantID, usuarioID, itemID pgtype.UUID, status string) error {
	var m db.MarcarItemBaremaRow
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		m, err = db.New(tx).MarcarItemBarema(ctx, db.MarcarItemBaremaParams{TenantID: tenantID, ID: itemID, Status: status, UsuarioID: usuarioID})
		if err != nil {
			return naoEncontrado(err, ErrItemNaoEncontrado, "marcar item do barema")
		}
		if !m.Mudou || status != statusItemRecebido {
			return nil
		}
		// Chave = item: o barramento ignora o (tenant, nome, chave) repetido, então o recebido conta uma vez por item.
		return eventos.Publicar(ctx, tx, tenantID, eventos.Evento{Nome: eventoItemBaremaRecebido, Chave: itemID.String(),
			Dados: eventos.Dados{"clienteId": m.ClienteID.String(), "itemId": itemID.String()}})
	})
	if err != nil {
		return err
	}
	if m.Mudou && status == statusItemRecebido {
		slog.InfoContext(ctx, EventoItemBaremaRecebido, "tenant_id", tenantID.String(), "cliente_id", m.ClienteID.String(),
			"item_id", itemID.String())
	}
	return nil
}

type corpoMarcar struct {
	Status string `json:"status"`
}

func marcarItemHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := uuidDoCaminho(r.PathValue("id"))
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloItemNaoEncontrado)
			return
		}
		if !chaveValida(r.Header.Get("Idempotency-Key")) {
			sessao.Problema(w, http.StatusBadRequest, tituloChaveInvalida)
			return
		}
		var c corpoMarcar
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, tituloMarcarInvalido)
			return
		}
		if c.Status != statusItemPendente && c.Status != statusItemRecebido {
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloStatusItemInvalido)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		err := MarcarItem(r.Context(), b, quem.TenantID, quem.UsuarioID, id, c.Status)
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
