package chat

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// MarcarLida zera as não lidas de quem pediu na conversa (item 4); só mexe na própria participação.
func MarcarLida(ctx context.Context, b Banco, quem sessao.Identidade, conversa pgtype.UUID) error {
	err := db.New(b).MarcarLida(ctx, db.MarcarLidaParams{TenantID: quem.TenantID, ConversaID: conversa, UsuarioID: quem.UsuarioID})
	if err != nil {
		return fmt.Errorf("marcar conversa do chat como lida: %w", err)
	}
	return nil
}

func lidaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		if err := MarcarLida(r.Context(), b, quem, id); err != nil {
			falhar(w, r, "marcar lida", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
