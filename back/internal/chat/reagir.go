package chat

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const avisoReacao = "chat.reacao"

// emojis são os 7 rápidos do NM ONE (lib/chat.ts:3, item 14); o CHECK da 0081 repete.
var emojis = []string{"👍", "❤️", "😂", "👏", "⚠️", "✅", "👀"}

// Reagir põe (tirar=false) ou tira a reação de quem pediu; repetir não muda nada nem avisa (PUT e DELETE idempotentes).
// Mensagem de conversa em que a pessoa não está, ou de outro tenant, dá ErrNaoEncontrada.
func Reagir(ctx context.Context, b Transacional, quem sessao.Identidade, mensagem pgtype.UUID, emoji string, tirar bool) error {
	conversa, err := conversaDaMensagem(ctx, b, quem, mensagem)
	if err != nil {
		return err
	}
	if !slices.Contains(emojis, emoji) {
		return &ErrRegra{"Reação fora das 7 do chat"}
	}
	p := db.ReagirParams{TenantID: quem.TenantID, MensagemID: mensagem, UsuarioID: quem.UsuarioID, Emoji: emoji}
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		var mudou int64
		var err error
		if tirar {
			mudou, err = q.TirarReacao(ctx, db.TirarReacaoParams(p))
		} else {
			mudou, err = q.Reagir(ctx, p)
		}
		if err != nil || mudou == 0 {
			return embrulhar("gravar reação", err)
		}
		// Decisão 001 e item 23: o aviso sai na mesma transação, só com o id da conversa.
		return embrulhar("avisar reação", q.Avisar(ctx, db.AvisarParams{TenantID: quem.TenantID, ConversaID: conversa, Tipo: avisoReacao}))
	})
}

func conversaDaMensagem(ctx context.Context, b Banco, quem sessao.Identidade, mensagem pgtype.UUID) (pgtype.UUID, error) {
	conversa, err := db.New(b).ConversaDaMensagem(ctx, db.ConversaDaMensagemParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: mensagem})
	if errors.Is(err, pgx.ErrNoRows) {
		return conversa, ErrNaoEncontrada
	}
	if err != nil {
		return conversa, fmt.Errorf("conversa da mensagem: %w", err)
	}
	return conversa, nil
}

// reagirHTTP responde PUT e DELETE /v1/chat/mensagens/{id}/reacoes/{emoji}: 404 antes de olhar o emoji, 204 sempre.
func reagirHTTP(b Transacional, tirar bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloMensagemNaoEncontrada)
			return
		}
		if err := Reagir(r.Context(), b, quem, id, r.PathValue("emoji"), tirar); err != nil {
			if errors.Is(err, ErrNaoEncontrada) {
				sessao.Problema(w, http.StatusNotFound, tituloMensagemNaoEncontrada)
				return
			}
			falhar(w, r, "reagir", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

const tituloMensagemNaoEncontrada = "Mensagem não encontrada"
