package conversa

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ApagarRespostaRapida apaga de vez, sem lixeira (regras 9, 12 e 14).
func ApagarRespostaRapida(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) error {
	q := db.New(b)
	if _, err := respostaQueMexe(ctx, q, quem, id); err != nil {
		return err
	}
	n, err := q.ApagarRespostaRapida(ctx, db.ApagarRespostaRapidaParams{TenantID: quem.TenantID, ID: id,
		UsuarioID: quem.UsuarioID, Gestor: quem.Papel.Alcanca(sessao.Gestor)})
	if err != nil {
		return fmt.Errorf("apagar resposta rápida: %w", err)
	}
	if n == 0 {
		return ErrRespostaNaoEncontrada // outra aba apagou antes
	}
	return nil
}

// apagarRespostaHTTP é o DELETE /v1/respostas-rapidas/{id}.
func apagarRespostaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := respostaDaRota(r)
		if err == nil {
			quem, _ := sessao.Ler(r.Context())
			err = ApagarRespostaRapida(r.Context(), b, quem, id)
		}
		if err != nil {
			recusarResposta(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
