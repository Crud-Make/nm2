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

// ApagarAnexo tira o anexo, solta o item do barema (volta a pendente) e apaga o arquivo (spec 031-D, cenário 32).
func ApagarAnexo(ctx context.Context, b Transacional, arq Arquivos, tenant, id pgtype.UUID) error {
	var midiaID pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		// Solta antes de apagar: o ON DELETE SET NULL zeraria o anexo_id e o item ficaria "recebido".
		if err := q.SoltarItemDoAnexo(ctx, db.SoltarItemDoAnexoParams{TenantID: tenant, AnexoID: id}); err != nil {
			return fmt.Errorf("soltar item do barema: %w", err)
		}
		var err error
		midiaID, err = q.ApagarAnexo(ctx, db.ApagarAnexoParams{TenantID: tenant, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAnexoNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("apagar anexo: %w", err)
		}
		return arq.ApagarAvulsa(ctx, tx, tenant, midiaID)
	})
	if err != nil {
		return err
	}
	// O arquivo sai só depois do commit; se falhar, sobra um arquivo sem linha, que ninguém alcança.
	if err := arq.RemoverArquivo(tenant, midiaID); err != nil {
		slog.WarnContext(ctx, "controladoria: remover arquivo do anexo", "tenant_id", tenant.String(), "erro", err)
	}
	return nil
}

func apagarAnexoHTTP(b Transacional, arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloAnexoAusente)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		err := ApagarAnexo(r.Context(), b, arq, tenant, id)
		switch {
		case errors.Is(err, ErrAnexoNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloAnexoAusente)
		case err != nil:
			falhar(w, r, "apagar anexo", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
