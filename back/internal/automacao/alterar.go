package automacao

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
)

// Alterar troca nome, gatilho, condições e ações. Sem configGatilho e com o mesmo gatilho, a configuração gravada
// fica (item 2; no nm-connect salvar apagava a do gatilho).
func (m *Modulo) Alterar(ctx context.Context, tenantID, usuarioID, id pgtype.UUID, e Entrada) (Regra, error) {
	atual, err := ver(ctx, db.New(m.pool), tenantID, id)
	if err != nil {
		return Regra{}, err
	}
	var cfg ConfigGatilho
	switch {
	case e.ConfigGatilho != nil:
		cfg = *e.ConfigGatilho
	case e.Gatilho == atual.Gatilho:
		cfg = atual.ConfigGatilho
	}
	escopo, err := m.validar(ctx, tenantID, e, cfg)
	if err != nil {
		return Regra{}, err
	}
	c, err := codificar(e, cfg, escopo)
	if err != nil {
		return Regra{}, err
	}
	n, err := db.New(m.pool).AlterarRegra(ctx, db.AlterarRegraParams{
		Nome: e.Nome, Gatilho: e.Gatilho, ConfigGatilho: c.cfg, Condicoes: c.condicoes, Acoes: c.acoes,
		AlteradaPor: usuarioID, TenantID: tenantID, ID: id, AlvoTipo: c.alvo, Escopo: c.escopo,
	})
	if err != nil {
		return Regra{}, fmt.Errorf("alterar regra: %w", err)
	}
	if n == 0 {
		return Regra{}, ErrNaoEncontrada
	}
	return m.Ver(ctx, tenantID, id)
}
