package usuario

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/nome"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// ErrForaDaEquipe é o usuário inexistente ou de outro escritório.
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

// PorNome acha na equipe as pessoas ditas pelo nome inteiro ou por parte dos nomes, sem ligar para acento e caixa; quem chama trata nenhuma e mais de uma.
func PorNome(equipe []Pessoa, dito string) []Pessoa {
	procurado := nome.Ler(dito)
	var achadas, inteiras []Pessoa
	for _, p := range equipe {
		if !procurado.Igual(p.Nome) {
			continue
		}
		achadas = append(achadas, p)
		if len(nome.Ler(p.Nome)) == len(procurado) {
			inteiras = append(inteiras, p)
		}
	}
	if len(procurado) > 1 && len(inteiras) > 0 { // "Rui Campos" não é o Rui Campos Filho
		return inteiras
	}
	return achadas
}

// Identidade monta a identidade de um usuário do tenant, com o papel de hoje, para quem age por ele fora de uma
// requisição (o agente da equipe, spec 057); sem sessão: SessaoID fica vazio. Usuário desativado depois de mandar a
// mensagem conta como fora da equipe: o agente não responde por ele.
func (m *Modulo) Identidade(ctx context.Context, tenantID, usuarioID pgtype.UUID) (sessao.Identidade, error) {
	u, err := db.New(m.pool).BuscarUsuario(ctx, db.BuscarUsuarioParams{TenantID: tenantID, ID: usuarioID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !u.Ativo) {
		return sessao.Identidade{}, ErrForaDaEquipe
	}
	if err != nil {
		return sessao.Identidade{}, fmt.Errorf("buscar usuário: %w", err)
	}
	return sessao.Identidade{TenantID: tenantID, UsuarioID: u.ID, Papel: sessao.Papel(u.Papel), Email: u.Email, Areas: u.Areas,
		DonoPlataforma: m.validador.donos[strings.ToLower(u.Email)]}, nil
}
