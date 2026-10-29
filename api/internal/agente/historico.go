package agente

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// Historico devolve as 50 versões mais novas do agente da chave (arquivado também), com quem criou e quem publicou (cenário 30).
func (m *Modulo) Historico(ctx context.Context, tenant pgtype.UUID, chave string) ([]Versao, error) {
	var linhas []db.ListarVersoesRow
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		if err := GarantirPapeis(ctx, tx, tenant, m.nicho); err != nil {
			return err
		}
		c, err := DaChave(ctx, tx, tenant, chave)
		if err != nil {
			return err
		}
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
	for i, l := range linhas {
		vs[i] = m.versao(l)
		ps[i] = &vs[i]
	}
	return vs, m.preencherNomes(ctx, tenant, ps)
}
