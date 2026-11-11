package tarefa

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// corNeutra é o padrão das colunas cor do ClickNM (0125), para a cor do ClickUp vazia ou fora do formato.
const corNeutra = "#6b7280"

// motivoDadoRecusado é o texto do relatório quando o NM recusa o dado do ClickUp (nome repetido, fora da regra).
const motivoDadoRecusado = "o NM recusou o dado (nome repetido ou fora da regra)"

// item grava um item num savepoint: o dado que o banco recusa (classe 22 ou 23) vira falha no relatório e o passo
// segue com os outros; qualquer outro erro derruba o passo.
func (e *execucao) item(ctx context.Context, tx pgx.Tx, f falhaImportacao, grava func(q *db.Queries) error) (bool, error) {
	sp, err := tx.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("savepoint da importação: %w", err)
	}
	err = grava(db.New(sp))
	if err == nil {
		if err := sp.Commit(ctx); err != nil {
			return false, fmt.Errorf("liberar savepoint: %w", err)
		}
		return true, nil
	}
	if errRollback := sp.Rollback(ctx); errRollback != nil {
		return false, errors.Join(err, errRollback)
	}
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok && (strings.HasPrefix(pe.Code, "22") || strings.HasPrefix(pe.Code, "23")) {
		f.Motivo = motivoDadoRecusado
		e.relatorio.falhou(f)
		return false, nil
	}
	return false, err
}

// corImportada normaliza a cor do ClickUp (#RRGGBB em qualquer caixa) para o formato do NM.
func corImportada(cor string) string {
	c := strings.ToLower(strings.TrimSpace(cor))
	if padraoCor.MatchString(c) {
		return c
	}
	return corNeutra
}
