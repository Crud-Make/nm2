package processo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// ErrPrazoForaDoAlcance é a data no passado ou a mais de 180 dias (o limite da tabela prazos).
var ErrPrazoForaDoAlcance = errors.New("data do prazo fora do alcance")

// ProcessoPorCNJ acha o processo do tenant pelo número (só dígitos comparados).
func ProcessoPorCNJ(ctx context.Context, b Banco, tenant pgtype.UUID, cnj string) (pgtype.UUID, error) {
	dig := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, cnj)
	var id pgtype.UUID
	err := b.QueryRow(ctx, `SELECT id FROM processos WHERE tenant_id = $1 AND regexp_replace(numero_cnj, '\D', '', 'g') = $2 LIMIT 1`,
		tenant, dig).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) || len(dig) != 20 {
		return pgtype.UUID{}, ErrNaoEncontrada
	}
	if err != nil {
		return id, fmt.Errorf("processo por cnj: %w", err)
	}
	return id, nil
}

// CriarPrazoDoCaco lança a movimentação manual de hoje (sem o Leitor: o Caco já leu) e o prazo corrido até limite,
// na transação de quem chama; o prazo.criado.v1 sai junto. autor é quem pediu ao Caco: a movimentação manual exige um.
// Devolve a movimentação (o Desfazer parte dela).
func CriarPrazoDoCaco(ctx context.Context, tx pgx.Tx, tenant, processoID, autor pgtype.UUID, texto string, limite time.Time) (pgtype.UUID, error) {
	hoje := data(time.Now())
	dias := int32(data(limite).Sub(hoje).Hours() / 24)
	if dias < 1 || dias > 180 {
		return pgtype.UUID{}, ErrPrazoForaDoAlcance
	}
	l, err := db.New(tx).LancarMovimentacao(ctx, db.LancarMovimentacaoParams{DataMovimento: diaPG(hoje), Texto: texto,
		TenantID: tenant, ProcessoID: processoID, CriadoPor: autor})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, ErrNaoEncontrada
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("movimentação do caco: %w", err)
	}
	if _, err := DefinirPrazo(ctx, tx, tenant, l.ID, dias, true, pgtype.UUID{}); err != nil {
		return pgtype.UUID{}, err
	}
	return l.ID, nil
}

// PrazoDaMovimentacao devolve o prazo da movimentação (zero se não há).
func PrazoDaMovimentacao(ctx context.Context, b Banco, tenant, mov pgtype.UUID) (pgtype.UUID, error) {
	var id pgtype.UUID
	err := b.QueryRow(ctx, `SELECT id FROM prazos WHERE tenant_id = $1 AND movimentacao_id = $2`, tenant, mov).Scan(&id)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return id, fmt.Errorf("prazo da movimentação: %w", err)
	}
	return id, nil
}

// DesfazerPrazoDoCaco apaga o prazo e a movimentação (manual ou do e-mail) que o Caco criou; quem ligou tarefa a ela apaga antes.
func DesfazerPrazoDoCaco(ctx context.Context, tx pgx.Tx, tenant, mov pgtype.UUID) error {
	for _, q := range []string{
		`DELETE FROM prazos WHERE tenant_id = $1 AND movimentacao_id = $2`,
		`DELETE FROM leituras_movimentacao WHERE tenant_id = $1 AND movimentacao_id = $2`,
		`DELETE FROM movimentacoes WHERE tenant_id = $1 AND id = $2 AND origem IN ('manual', 'email')`,
	} {
		if _, err := tx.Exec(ctx, q, tenant, mov); err != nil {
			return fmt.Errorf("desfazer prazo do caco: %w", err)
		}
	}
	return nil
}
