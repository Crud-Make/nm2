package chat

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Silenciar liga ou desliga o silêncio só para quem pediu (item 19); não muda o contador nem avisa ninguém.
func Silenciar(ctx context.Context, b Banco, quem sessao.Identidade, conversa pgtype.UUID, silenciado bool) error {
	err := db.New(b).SilenciarConversa(ctx, db.SilenciarConversaParams{TenantID: quem.TenantID, ConversaID: conversa, UsuarioID: quem.UsuarioID, Silenciado: silenciado})
	return embrulhar("silenciar conversa", err)
}

type corpoSilenciado struct {
	Silenciado *bool `json:"silenciado"`
}

func silenciarHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c corpoSilenciado
		if !lerCorpo(w, r, &c) {
			return
		}
		if c.Silenciado == nil {
			sessao.Problema(w, http.StatusBadRequest, "Dados do chat inválidos")
			return
		}
		if err := Silenciar(r.Context(), b, quem, id, *c.Silenciado); err != nil {
			falhar(w, r, "silenciar conversa", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
