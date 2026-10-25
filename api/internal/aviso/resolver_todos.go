package aviso

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/aviso/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ResolverTodos fecha todos os abertos do tenant, não só os da tela.
func ResolverTodos(ctx context.Context, d DBTX, quem sessao.Identidade) (int64, error) {
	n, err := db.New(d).ResolverTodos(ctx, db.ResolverTodosParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID})
	if err != nil {
		return 0, fmt.Errorf("resolver todos os avisos: %w", err)
	}
	slog.InfoContext(ctx, "aviso.resolvido.v1", "quantidade", n, "automatico", false)
	return n, nil
}
