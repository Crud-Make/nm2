package chat

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// TotalNaoLidas é o contador do menu (item 27), contado no banco com as regras da lista.
func TotalNaoLidas(ctx context.Context, b Banco, quem sessao.Identidade) (int64, error) {
	total, err := db.New(b).TotalNaoLidas(ctx, db.TotalNaoLidasParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID})
	if err != nil {
		return 0, fmt.Errorf("total de não lidas do chat: %w", err)
	}
	return total, nil
}

func naoLidasHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		total, err := TotalNaoLidas(r.Context(), b, quem)
		if err != nil {
			falhar(w, r, "total de não lidas", err)
			return
		}
		responder(w, http.StatusOK, map[string]int64{"total": total})
	}
}
