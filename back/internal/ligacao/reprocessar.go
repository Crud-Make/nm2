package ligacao

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/ligacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Reprocessar é o "Gerar de novo" (item 9): só quem virou para ouvindo enfileira (decisão 003); a transcrição guardada
// fica, e o job refaz só o parecer.
func (s *Servico) Reprocessar(ctx context.Context, tenant, id pgtype.UUID) (Detalhe, error) {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		l, err := s.q.WithTx(tx).MarcarOuvindo(ctx, db.MarcarOuvindoParams{ID: id, TenantID: tenant})
		if err != nil {
			return err
		}
		if err := s.enfileirar(ctx, tx, tenant, id); err != nil {
			return err
		}
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: eventoReprocessar, Chave: chaveEvento(l),
			Dados: eventos.Dados{"ligacaoId": id.String()}})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := s.Ver(ctx, tenant, id); err != nil {
			return Detalhe{}, err
		}
		return Detalhe{}, ErrConflito
	}
	if err != nil {
		return Detalhe{}, fmt.Errorf("reprocessar ligação: %w", err)
	}
	return s.Ver(ctx, tenant, id)
}
