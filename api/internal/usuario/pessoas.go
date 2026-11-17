package usuario

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// ErrForaDaEquipe é o usuário inexistente, inativo ou de outro escritório.
var ErrForaDaEquipe = errors.New("usuário fora da equipe ativa")

// Pessoa é um usuário ativo do escritório, como o agente da equipe o vê (spec 057).
type Pessoa struct {
	ID   pgtype.UUID
	Nome string
}

// Equipe devolve as pessoas ativas do tenant por nome.
func (m *Modulo) Equipe(ctx context.Context, tenantID pgtype.UUID) ([]Pessoa, error) {
	linhas, err := db.New(m.pool).ListarEquipe(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar equipe: %w", err)
	}
	ps := make([]Pessoa, len(linhas))
	for i, l := range linhas {
		ps[i] = Pessoa{ID: l.ID, Nome: l.Nome}
	}
	return ps, nil
}

// Identidade monta a identidade de um usuário ativo do tenant, com o papel de hoje, para quem age por ele fora de uma
// requisição (o agente da equipe, spec 057); sem sessão: SessaoID fica vazio.
func (m *Modulo) Identidade(ctx context.Context, tenantID, usuarioID pgtype.UUID) (sessao.Identidade, error) {
	linhas, err := db.New(m.pool).ListarEquipe(ctx, tenantID)
	if err != nil {
		return sessao.Identidade{}, fmt.Errorf("listar equipe: %w", err)
	}
	for _, l := range linhas {
		if l.ID == usuarioID {
			return sessao.Identidade{TenantID: tenantID, UsuarioID: l.ID, Papel: sessao.Papel(l.Papel), Email: l.Email,
				DonoPlataforma: m.validador.donos[strings.ToLower(l.Email)]}, nil
		}
	}
	return sessao.Identidade{}, ErrForaDaEquipe
}
