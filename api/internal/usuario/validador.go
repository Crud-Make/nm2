package usuario

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// Validador cumpre sessao.Validador: acha a sessão viva numa consulta e desliza o prazo.
type Validador struct {
	pool  *pgxpool.Pool
	donos map[string]bool // e-mails de DONOS_PLATAFORMA, em minúsculas (decisão 013)
}

// Validar devolve a identidade da sessão; desconhecida, vencida, revogada ou de usuário inativo dá sessao.ErrSemSessao.
func (v *Validador) Validar(ctx context.Context, tokenHash []byte) (sessao.Identidade, error) {
	q := db.New(v.pool)
	s, err := q.ValidarSessao(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return sessao.Identidade{}, sessao.ErrSemSessao
	}
	if err != nil {
		return sessao.Identidade{}, fmt.Errorf("validar sessão: %w", err)
	}
	// O UPDATE só regrava se o último uso tem mais de 1 minuto: zero linhas é o caso comum, não erro.
	if _, err := q.TocarSessao(ctx, db.TocarSessaoParams{ID: s.ID, TenantID: s.TenantID}); err != nil {
		return sessao.Identidade{}, fmt.Errorf("tocar sessão: %w", err)
	}
	return sessao.Identidade{SessaoID: s.ID, TenantID: s.TenantID, UsuarioID: s.UsuarioID, Papel: sessao.Papel(s.Papel),
		Email: s.Email, Areas: s.Areas, DonoPlataforma: v.donos[strings.ToLower(s.Email)]}, nil
}
