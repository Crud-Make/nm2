package agente

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// Historico devolve as 50 versões mais novas do agente da chave (arquivado também), com quem criou e quem publicou (cenário 30).
func (m *Modulo) Historico(ctx context.Context, tenant pgtype.UUID, chave string) ([]Versao, error) {
	var linhas []db.ListarVersoesRow
	var agenteID pgtype.UUID
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		if err := GarantirPapeis(ctx, tx, tenant, m.nicho); err != nil {
			return err
		}
		c, err := DaChave(ctx, tx, tenant, chave)
		if err != nil {
			return err
		}
		agenteID = c.ID
		if linhas, err = db.New(tx).ListarVersoes(ctx, db.ListarVersoesParams{TenantID: tenant, AgenteID: c.ID}); err != nil {
			return fmt.Errorf("listar versões: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	vs := make([]Versao, len(linhas))
	ps := make([]*Versao, len(linhas))
	alvo := make(map[versaoDoAgente]*Versao, len(linhas))
	for i, l := range linhas {
		vs[i] = m.versao(l)
		ps[i] = &vs[i]
		alvo[versaoDoAgente{agenteID, l.Numero}] = &vs[i]
	}
	if err := m.preencherVetos(ctx, tenant, agenteID, alvo); err != nil {
		return nil, err
	}
	return vs, m.preencherNomes(ctx, tenant, ps)
}

// versaoDoAgente identifica a versão entre os agentes do escritório.
type versaoDoAgente struct {
	agente pgtype.UUID
	numero int32
}

// preencherVetos conta os vetos dos atendimentos de cada versão do alvo (spec 052, cenário 3); agente nulo = todos.
func (m *Modulo) preencherVetos(ctx context.Context, tenant, agente pgtype.UUID, alvo map[versaoDoAgente]*Versao) error {
	linhas, err := db.New(m.pool).VetosPorVersao(ctx, db.VetosPorVersaoParams{TenantID: tenant, Agente: agente})
	if err != nil {
		return fmt.Errorf("vetos por versão: %w", err)
	}
	for _, l := range linhas {
		if v, ok := alvo[versaoDoAgente{l.AgenteID, l.Numero}]; ok {
			v.VetosPorTipo = append(v.VetosPorTipo, Contagem{Codigo: l.Codigo, Vezes: int(l.Vezes)})
		}
	}
	return nil
}
