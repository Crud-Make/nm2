package chat

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Sair apaga a participação de quem pediu (item 21) e avisa chat.conversa; quem não participa recebe ErrNaoEncontrada.
// Na conversa com o agente, sair é o "apagar" do menu (Thiago, 13/12/2026).
func Sair(ctx context.Context, b Transacional, quem sessao.Identidade, conversa pgtype.UUID) error {
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := q.SairDaConversa(ctx, db.SairDaConversaParams{TenantID: quem.TenantID, ConversaID: conversa, UsuarioID: quem.UsuarioID})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrada
		}
		if err := q.DeixarDeSerPrincipal(ctx, db.DeixarDeSerPrincipalParams{TenantID: quem.TenantID, ConversaID: conversa}); err != nil {
			return err
		}
		return q.Avisar(ctx, db.AvisarParams{TenantID: quem.TenantID, ConversaID: conversa, Tipo: avisoConversa})
	})
	return embrulhar("sair da conversa", err)
}

func sairHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		if err := Sair(r.Context(), b, quem, id); err != nil {
			falhar(w, r, "sair da conversa", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
