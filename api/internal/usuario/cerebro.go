package usuario

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// Senha do segundo cérebro (spec 065): trava ver e editar o manual e a base de conhecimento; o atendimento segue.
const (
	prazoDestrava = 30 * time.Minute
	janelaCerebro = 15 * time.Minute
	TituloTravado = "Segundo cérebro travado"
	statusTravado = http.StatusLocked
)

var (
	errCerebroDefinida = errors.New("a senha do segundo cérebro já foi definida")
	errCerebroSemSenha = errors.New("o segundo cérebro não tem senha")
	errCerebroNaoDono  = errors.New("só quem definiu a senha do segundo cérebro pode usá-la")
)

// EstadoCerebro é o que a tela precisa para pedir a senha ou mostrar o formulário de definir.
type EstadoCerebro struct {
	Definida      bool
	SouDono       bool
	DestravadoAte *time.Time
}

// VerCerebro diz se há senha, se quem pede é o dono e até quando a sessão está destravada.
func (m *Modulo) VerCerebro(ctx context.Context, quem sessao.Identidade) (EstadoCerebro, error) {
	q := db.New(m.pool)
	s, err := q.CerebroSenha(ctx, quem.TenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return EstadoCerebro{}, nil
	}
	if err != nil {
		return EstadoCerebro{}, fmt.Errorf("ler senha do cérebro: %w", err)
	}
	e := EstadoCerebro{Definida: true, SouDono: s.UsuarioID == quem.UsuarioID}
	ate, err := q.CerebroDestravadoAte(ctx, db.CerebroDestravadoAteParams{SessaoID: quem.SessaoID, TenantID: quem.TenantID})
	switch {
	case err == nil:
		e.DestravadoAte = &ate.Time
	case !errors.Is(err, pgx.ErrNoRows):
		return EstadoCerebro{}, fmt.Errorf("ler destrava do cérebro: %w", err)
	}
	return e, nil
}

// CerebroTravado responde à ferramenta do agente de ensino: senha definida e sessão sem destrava viva.
func (m *Modulo) CerebroTravado(ctx context.Context, quem sessao.Identidade) (bool, error) {
	t, err := db.New(m.pool).CerebroTravadoPorSessao(ctx, db.CerebroTravadoPorSessaoParams{ID: quem.SessaoID, TenantID: quem.TenantID})
	if err != nil {
		return false, fmt.Errorf("conferir trava do cérebro: %w", err)
	}
	return t, nil
}

// TravarCerebro envolve as rotas do manual e da base: travado, 423 antes de tudo; sem cookie ou sessão
// desconhecida, segue para o Proteger da rota dar o 401.
func (m *Modulo) TravarCerebro(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(sessao.NomeCookie); err == nil && c.Value != "" {
			travado, err := db.New(m.pool).CerebroTravadoPorToken(r.Context(), sessao.HashToken(c.Value))
			if err != nil {
				falharConfig(w, r, "conferir trava do cérebro", err)
				return
			}
			if travado {
				sessao.Problema(w, statusTravado, TituloTravado)
				return
			}
		}
		h(w, r)
	}
}
