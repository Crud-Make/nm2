package chat

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Arquivar arquiva a conversa para todos (item 20); qualquer participante pode e repetir não muda a data.
func Arquivar(ctx context.Context, b Transacional, quem sessao.Identidade, conversa pgtype.UUID) error {
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.ArquivarConversa(ctx, db.ArquivarConversaParams{TenantID: quem.TenantID, ID: conversa}); err != nil {
			return err
		}
		return q.Avisar(ctx, db.AvisarParams{TenantID: quem.TenantID, ConversaID: conversa, Tipo: avisoConversa})
	})
	return embrulhar("arquivar conversa", err)
}

func arquivarHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		if err := Arquivar(r.Context(), b, quem, id); err != nil {
			falhar(w, r, "arquivar conversa", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
