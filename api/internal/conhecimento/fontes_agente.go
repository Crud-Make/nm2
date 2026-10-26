package conhecimento

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// FontesDoAgente devolve os materiais que o agente do papel consulta (cenário 12).
func (s *Servico) FontesDoAgente(ctx context.Context, tenant pgtype.UUID, papel string) ([]pgtype.UUID, error) {
	agenteID, err := s.agenteObrigatorio(ctx, tenant, papel)
	if err != nil {
		return nil, err
	}
	ids, err := db.New(s.pool).LerFontesAgente(ctx, db.LerFontesAgenteParams{TenantID: tenant, AgenteID: agenteID})
	if err != nil {
		return nil, fmt.Errorf("ler fontes do agente: %w", err)
	}
	return ids, nil
}

// DefinirFontesDoAgente troca a lista inteira; fonte de outro tenant, arquivada ou inexistente desfaz tudo (422).
func (s *Servico) DefinirFontesDoAgente(ctx context.Context, tenant pgtype.UUID, papel string, ids []pgtype.UUID) error {
	agenteID, err := s.agenteObrigatorio(ctx, tenant, papel)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.LimparFontesAgente(ctx, db.LimparFontesAgenteParams{TenantID: tenant, AgenteID: agenteID}); err != nil {
			return fmt.Errorf("limpar fontes do agente: %w", err)
		}
		n, err := q.VincularFontesAgente(ctx, db.VincularFontesAgenteParams{TenantID: tenant, AgenteID: agenteID, FonteIds: ids})
		if err != nil {
			return fmt.Errorf("vincular fontes do agente: %w", err)
		}
		if n != int64(len(ids)) {
			return errFonteInvalida
		}
		return nil
	})
}

// agenteObrigatorio: nas rotas do agente o papel vem no caminho e não pode faltar.
func (s *Servico) agenteObrigatorio(ctx context.Context, tenant pgtype.UUID, papel string) (pgtype.UUID, error) {
	if papel == "" {
		return pgtype.UUID{}, errPapel
	}
	return s.agenteDoPapel(ctx, tenant, papel)
}
