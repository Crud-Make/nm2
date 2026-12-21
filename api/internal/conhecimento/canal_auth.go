package conhecimento

import (
	"context"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type chaveTokenCanal struct{}

// tokenCanalDe é o id da chave do canal que autenticou a chamada (para o log); zero fora do canal.
func tokenCanalDe(ctx context.Context) pgtype.UUID {
	v, _ := ctx.Value(chaveTokenCanal{}).(pgtype.UUID)
	return v
}

// protegerCanal é o x-auth chave-canal (decisão 034): Bearer nmcc_..., limite por chave antes do banco, chave não
// revogada; o tenant e o autor vêm da linha da chave. A identidade é a mínima: atendente, sem direção e sem áreas.
func (s *Servico) protegerCanal(lim *limite.Contador, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		segredo, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || !strings.HasPrefix(segredo, prefixoCanal) {
			sessao.Problema(w, http.StatusUnauthorized, "chave ausente")
			return
		}
		hash := hashDaChave(segredo)
		if esgotado, espera := lim.Tentar(hex.EncodeToString(hash)); esgotado {
			sessao.Recusar(w, espera)
			return
		}
		l, err := db.New(s.pool).UsarTokenCanal(r.Context(), hash)
		if errors.Is(err, pgx.ErrNoRows) {
			sessao.Problema(w, http.StatusUnauthorized, "chave invalida")
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "conhecimento: validar chave do canal", "erro", err)
			sessao.Problema(w, http.StatusInternalServerError, "erro interno")
			return
		}
		ctx := sessao.ComIdentidade(r.Context(), sessao.Identidade{TenantID: l.TenantID, UsuarioID: l.CriadoPor, Papel: sessao.Atendente})
		h(w, r.WithContext(context.WithValue(ctx, chaveTokenCanal{}, l.ID)))
	}
}

// logCanal registra a chamada da máquina: chave, base, hash e ação; nunca o texto (spec 095, item 9).
func logCanal(ctx context.Context, acao, chave, hash string) {
	tenant, _ := sessao.TenantID(ctx)
	slog.InfoContext(ctx, "conhecimento: canal", "acao", acao, "tenant_id", tenant.String(),
		"token_id", tokenCanalDe(ctx).String(), "chave", chave, "hash", hash)
}
