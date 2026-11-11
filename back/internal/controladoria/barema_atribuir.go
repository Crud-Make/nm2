package controladoria

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// AtribuirBarema copia os itens do modelo para a pasta e devolve o barema (cenários 26 e 27).
// Atribuir de novo ou modelo sem item não grava nada nem publica barema_atribuido.
func AtribuirBarema(ctx context.Context, b Transacional, tenantID, clienteID, modeloID pgtype.UUID) (Barema, error) {
	var novos int64
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if _, err := q.BuscarCliente(ctx, db.BuscarClienteParams{TenantID: tenantID, ID: clienteID}); err != nil {
			return naoEncontrado(err, ErrClienteNaoEncontrado, "buscar cliente")
		}
		if _, err := q.BuscarModeloBarema(ctx, db.BuscarModeloBaremaParams{TenantID: tenantID, ID: modeloID}); err != nil {
			return naoEncontrado(err, ErrModeloNaoEncontrado, "buscar modelo de barema")
		}
		var err error
		novos, err = q.AtribuirModeloBarema(ctx, db.AtribuirModeloBaremaParams{TenantID: tenantID, ClienteID: clienteID, ModeloID: modeloID})
		if err != nil {
			return fmt.Errorf("atribuir modelo de barema: %w", err)
		}
		if novos == 0 {
			return nil
		}
		return eventos.Publicar(ctx, tx, tenantID, eventos.Evento{Nome: eventoBaremaAtribuido,
			Chave: clienteID.String() + ":" + modeloID.String(),
			Dados: eventos.Dados{"clienteId": clienteID.String(), "modeloId": modeloID.String()}})
	})
	if err != nil {
		return Barema{}, err
	}
	if novos > 0 {
		slog.InfoContext(ctx, EventoBaremaAtribuido, "tenant_id", tenantID.String(), "cliente_id", clienteID.String(),
			"modelo_id", modeloID.String())
	}
	return VerBarema(ctx, b, tenantID, clienteID)
}

// naoEncontrado troca o ErrNoRows pelo erro de domínio e embrulha o resto.
func naoEncontrado(err, dominio error, onde string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio
	}
	return fmt.Errorf("%s: %w", onde, err)
}

type corpoAtribuir struct {
	ModeloID string `json:"modeloId"`
}

func atribuirBaremaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := uuidDoCaminho(r.PathValue("id"))
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		if !chaveValida(r.Header.Get("Idempotency-Key")) {
			sessao.Problema(w, http.StatusBadRequest, tituloChaveInvalida)
			return
		}
		var c corpoAtribuir
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, tituloAtribuirInvalido)
			return
		}
		modelo, ok := uuidDoCaminho(c.ModeloID)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, tituloAtribuirInvalido)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		bar, err := AtribuirBarema(r.Context(), b, tenant, id, modelo)
		switch {
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case errors.Is(err, ErrModeloNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloModeloNaoEncontrado)
		case err != nil:
			falhar(w, r, "atribuir barema", err)
		default:
			responder(w, http.StatusOK, bar)
		}
	}
}
