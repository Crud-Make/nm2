package aviso

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/aviso/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ResolverTodos fecha todos os abertos do tenant, não só os da tela.
func ResolverTodos(ctx context.Context, d Transacional, quem sessao.Identidade) (int64, error) {
	var n int64
	err := eventos.EmTransacao(ctx, d, func(tx pgx.Tx) error {
		rs, err := db.New(tx).ResolverTodos(ctx, db.ResolverTodosParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID})
		if err != nil {
			return fmt.Errorf("resolver todos os avisos: %w", err)
		}
		n = int64(len(rs))
		return publicarResolvidos(ctx, tx, rs)
	})
	if err != nil {
		return 0, err
	}
	slog.InfoContext(ctx, string(EventoResolvido), "quantidade", n, "automatico", false)
	return n, nil
}
