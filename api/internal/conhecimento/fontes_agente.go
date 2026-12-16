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

// DefinirFontesDoAgente troca a lista inteira (agente arquivado é 404); fonte de outro tenant, arquivada ou inexistente desfaz tudo (422).
func (s *Servico) DefinirFontesDoAgente(ctx context.Context, tenant pgtype.UUID, papel string, ids []pgtype.UUID) error {
	agenteID, err := s.agenteParaEscrever(ctx, tenant, papel)
	if err != nil {
		return err
	}
	internas, err := db.New(s.pool).ContarInternas(ctx, db.ContarInternasParams{TenantID: tenant, FonteIds: ids})
	if err != nil {
		return fmt.Errorf("conferir material interno: %w", err)
	}
	if internas > 0 {
		return errFonteInterna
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

// agenteParaEscrever: mudar o material de agente arquivado é como mudar o de um que não existe (spec 029).
func (s *Servico) agenteParaEscrever(ctx context.Context, tenant pgtype.UUID, papel string) (pgtype.UUID, error) {
	if papel == "" {
		return pgtype.UUID{}, errPapel
	}
	c, err := s.chaveDoAgente(ctx, tenant, papel)
	if err == nil && c.Arquivado {
		return pgtype.UUID{}, ErrNaoEncontrada
	}
	return c.ID, err
}
