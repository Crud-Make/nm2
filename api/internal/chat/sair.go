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
// Da conversa com o agente não se sai (spec 057).
func Sair(ctx context.Context, b Transacional, quem sessao.Identidade, conversa pgtype.UUID) error {
	if err := recusarNoAgente(ctx, b, quem.TenantID, conversa, "Não dá para sair da conversa com o agente"); err != nil {
		return err
	}
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := q.SairDaConversa(ctx, db.SairDaConversaParams{TenantID: quem.TenantID, ConversaID: conversa, UsuarioID: quem.UsuarioID})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNaoEncontrada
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
