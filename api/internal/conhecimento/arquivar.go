package conhecimento

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// Arquivar tira a fonte da busca na hora; repetir dá o mesmo resultado (cenário 11).
func (s *Servico) Arquivar(ctx context.Context, tenant, id pgtype.UUID) error {
	n, err := db.New(s.pool).ArquivarFonte(ctx, db.ArquivarFonteParams{TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("arquivar fonte: %w", err)
	}
	if n == 0 {
		_, err = lerFonte(ctx, s.pool, tenant, id) // já arquivada passa; inexistente ou de outro tenant é 404
		return err
	}
	slog.InfoContext(ctx, "conhecimento.arquivado.v1", "tenant_id", tenant.String(), "fonte_id", id.String())
	return nil
}
