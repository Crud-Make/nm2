package conhecimento

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conhecimento/internal/db"
)

// Reindexar põe a fonte na fila de novo, depois de falha ou de a chave voltar.
func (s *Servico) Reindexar(ctx context.Context, tenant, id pgtype.UUID) (Fonte, error) {
	var f Fonte
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		atual, err := lerFonte(ctx, tx, tenant, id)
		if err != nil {
			return err
		}
		if atual.Estado == estadoArquivada {
			return errArquivada
		}
		if _, err := db.New(tx).MarcarEstadoFonte(ctx, db.MarcarEstadoFonteParams{TenantID: tenant, ID: id, Estado: estadoIndexando}); err != nil {
			return fmt.Errorf("marcar indexando: %w", err)
		}
		atual.Estado, atual.Motivo = estadoIndexando, ""
		f = deLida(atual)
		return s.enfileirar(ctx, tx, tenant, id)
	})
	return f, err
}
