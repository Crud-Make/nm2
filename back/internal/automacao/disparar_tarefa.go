package automacao

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// fonteSistema é a fonte do fato que não diz quem o causou, como a coluna fonte da execução.
const fonteSistema = "sistema"

// dispararTarefa segue a ordem da conversa: regras ativas, escopo, condições e só então a execução (spec 055-E1).
// A tarefa é lida na hora; a apagada ou arquivada, o fato sem tarefa e o causado por automação são descartados.
func (m *Modulo) dispararTarefa(ctx context.Context, a gatilho.DispararArgs) error {
	fonte := fonteDoFato(a.Fato)
	if !a.Fato.TarefaID.Valid || fonte == fonteAutomacao {
		return nil
	}
	linhas, err := db.New(m.pool).RegrasAtivasPorGatilho(ctx, db.RegrasAtivasPorGatilhoParams{TenantID: a.TenantID, Gatilho: string(a.Gatilho)})
	if err != nil {
		return fmt.Errorf("regras do gatilho: %w", err)
	}
	regras, err := decodificarAtivas(linhas)
	if err != nil || len(regras) == 0 {
		return err
	}
	t, err := tarefa.AlvoDaTarefa(ctx, m.pool, a.TenantID, a.Fato.TarefaID)
	if errors.Is(err, tarefa.ErrNaoEncontrada) || (err == nil && t.Arquivada) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("tarefa do fato: %w", err)
	}
	al := alvoTarefa{t: t, fonte: fonte, agora: time.Now()}
	var ids []pgtype.UUID
	for _, r := range regras {
		if r.Escopo.cobre(t, fonte) && passaTarefa(r.Condicoes, al) {
			ids = append(ids, r.ID)
		}
	}
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		return criarExecucoesTarefa(ctx, tx, a.TenantID, a.Fato, fonte, ids)
	})
}

func fonteDoFato(f gatilho.Fato) string {
	if f.Fonte == "" {
		return fonteSistema
	}
	return f.Fonte
}

// criarExecucoesTarefa grava a execução com tarefa_id e fonte; a chave do evento barra a repetição, como na conversa.
func criarExecucoesTarefa(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, f gatilho.Fato, fonte string, regras []pgtype.UUID) error {
	q := db.New(tx)
	var jobs []river.InsertManyParams
	for _, r := range regras {
		id, err := q.InserirExecucaoTarefa(ctx, db.InserirExecucaoTarefaParams{
			TenantID: tenantID, RegraID: r, ChaveEvento: f.Chave, TarefaID: f.TarefaID, Fonte: fonte,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return fmt.Errorf("gravar execução de tarefa: %w", err)
		}
		jobs = append(jobs, river.InsertManyParams{Args: ExecutarArgs{TenantID: tenantID, ExecucaoID: id}})
	}
	return enfileirar(ctx, tx, jobs)
}
