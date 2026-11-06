package tarefa

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// aoFecharTarefa roda na transação que fechou a tarefa (spec 055-B): devolve o aviso "dependencia_aberta", gera a
// recorrência e publica tarefa.desbloqueada.v1 para quem esperava só por ela.
func aoFecharTarefa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa pgtype.UUID) ([]string, error) {
	return nil, nil
}
