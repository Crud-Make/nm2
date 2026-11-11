package automacao

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// contextoDaTarefa relê a tarefa e o nó do escopo na hora de executar; o que sumiu deixa a execução pulada com o
// motivo (spec 055-E1). ok false: a execução já ficou gravada.
func (m *Modulo) contextoDaTarefa(ctx context.Context, c acao.Contexto, p pendente) (acao.Contexto, bool, error) {
	pular := func(motivo string) (acao.Contexto, bool, error) {
		return c, false, m.salvar(ctx, c.TenantID, c.ExecucaoID, completar(p.feitas, p.regra.Acoes, acao.Pulada, motivo), time.Time{})
	}
	if e := p.regra.Escopo; e.NoID.Valid {
		existe, err := tarefa.NoExiste(ctx, m.pool, c.TenantID, e.NoTipo, e.NoID)
		if err != nil {
			return c, false, fmt.Errorf("nó do escopo: %w", err)
		}
		if !existe {
			return pular(motivoNoSumiu)
		}
	}
	t, err := tarefa.AlvoDaTarefa(ctx, m.pool, c.TenantID, c.TarefaID)
	if errors.Is(err, tarefa.ErrNaoEncontrada) || (err == nil && t.Arquivada) {
		return pular(motivoTarefaSumiu)
	}
	if err != nil {
		return c, false, fmt.Errorf("tarefa da execução: %w", err)
	}
	return c, true, nil
}
