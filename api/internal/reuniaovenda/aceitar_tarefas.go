package reuniaovenda

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// AceitarTarefas cria pelo caso de uso de tarefas as sugestões escolhidas, com quem aceita como responsável;
// a já aceita é ignorada (idempotente). Tarefas e marcação nascem juntas ou nenhuma.
func AceitarTarefas(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID, indices []int) (Reuniao, error) {
	if len(indices) == 0 || len(indices) > 20 {
		return Reuniao{}, ErrInvalido
	}
	var r Reuniao
	err := pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		var err error
		if r, err = buscar(ctx, tx, quem.TenantID, id, "FOR UPDATE"); err != nil {
			return err
		}
		if r.Analise == nil {
			return ErrConflito
		}
		for _, i := range indices {
			if i < 0 || i >= len(r.Analise.TarefasSugeridas) {
				return ErrInvalido
			}
			s := &r.Analise.TarefasSugeridas[i]
			if s.Aceita {
				continue
			}
			n := tarefa.Nova{Descricao: s.Titulo, ResponsavelID: quem.UsuarioID}
			if s.Prazo != nil {
				if d, err := time.ParseInLocation(time.DateOnly, *s.Prazo, time.UTC); err == nil {
					n.Prazo = pgtype.Timestamptz{Time: d, Valid: true}
				}
			}
			tid, err := tarefa.CriarNaTransacao(ctx, tx, quem.TenantID, quem.UsuarioID, n)
			if errors.Is(err, tarefa.ErrPedidoInvalido) {
				return ErrInvalido
			}
			if err != nil {
				return err
			}
			s.Aceita, s.TarefaID = true, &tid
		}
		_, err = tx.Exec(ctx, `UPDATE reunioes_venda SET analise = $3 WHERE tenant_id = $1 AND id = $2`, quem.TenantID, id, r.Analise)
		return err
	})
	if err != nil && !errors.Is(err, ErrNaoEncontrada) && !errors.Is(err, ErrConflito) && !errors.Is(err, ErrInvalido) {
		return r, fmt.Errorf("aceitar tarefas sugeridas: %w", err)
	}
	return r, err
}
