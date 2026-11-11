package automacao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
)

// Criar grava a regra pausada (item 1): liga só quando o admin disser que está pronta.
func (m *Modulo) Criar(ctx context.Context, tenantID, usuarioID pgtype.UUID, e Entrada) (Regra, error) {
	var cfg ConfigGatilho
	if e.ConfigGatilho != nil {
		cfg = *e.ConfigGatilho
	}
	escopo, err := m.validar(ctx, tenantID, e, cfg)
	if err != nil {
		return Regra{}, err
	}
	c, err := codificar(e, cfg, escopo)
	if err != nil {
		return Regra{}, err
	}
	id, err := db.New(m.pool).CriarRegra(ctx, db.CriarRegraParams{
		TenantID: tenantID, Nome: e.Nome, Gatilho: e.Gatilho, ConfigGatilho: c.cfg, Condicoes: c.condicoes,
		Acoes: c.acoes, AlteradaPor: usuarioID, AlvoTipo: c.alvo, Escopo: c.escopo,
	})
	if err != nil {
		return Regra{}, fmt.Errorf("criar regra: %w", err)
	}
	return m.Ver(ctx, tenantID, id)
}
