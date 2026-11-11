package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// VerRetorno devolve o retorno vivo da conversa; sem ele, ErrSemRetorno; conversa de outro escritório,
// ErrConversaNaoEncontrada.
func VerRetorno(ctx context.Context, b DBTX, tenant, conv pgtype.UUID) (Retorno, error) {
	r, err := db.New(b).VerRetornoVivo(ctx, db.VerRetornoVivoParams{TenantID: tenant, ConversaID: conv})
	if errors.Is(err, pgx.ErrNoRows) {
		if err := conversaDoTenant(ctx, b, tenant, conv); err != nil {
			return Retorno{}, err
		}
		return Retorno{}, ErrSemRetorno
	}
	if err != nil {
		return Retorno{}, fmt.Errorf("ver retorno: %w", err)
	}
	return retornoDe(r), nil
}

// ConversasComRetorno diz, das conversas dadas, quais a automação "sem resposta" não cobra: retorno vivo ou
// disparado há menos de 24 h (cenário 11). Uma query para a página inteira.
func ConversasComRetorno(ctx context.Context, b DBTX, tenant pgtype.UUID, conversas []pgtype.UUID) (map[pgtype.UUID]bool, error) {
	ids, err := db.New(b).ConversasComRetornoRecente(ctx, db.ConversasComRetornoRecenteParams{TenantID: tenant, ConversaIds: conversas})
	if err != nil {
		return nil, fmt.Errorf("conversas com retorno: %w", err)
	}
	com := make(map[pgtype.UUID]bool, len(ids))
	for _, id := range ids {
		com[id] = true
	}
	return com, nil
}
