package automacao

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/automacao/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// Disparador confere as regras ligadas do gatilho contra o fato e cria uma execução por regra que casou.
type Disparador struct {
	river.WorkerDefaults[gatilho.DispararArgs]
	m *Modulo
}

// NewDisparador recebe o módulo do main.
func NewDisparador(m *Modulo) *Disparador { return &Disparador{m: m} }

// Work lê canal, origem e etiquetas da conversa na hora; o fato só traz o que não fica na conversa.
func (d *Disparador) Work(ctx context.Context, job *river.Job[gatilho.DispararArgs]) error {
	return d.m.disparar(ctx, job.Args)
}

func (m *Modulo) disparar(ctx context.Context, a gatilho.DispararArgs) error {
	if !a.Fato.ConversaID.Valid {
		return nil
	}
	regras, err := db.New(m.pool).RegrasAtivasPorGatilho(ctx, db.RegrasAtivasPorGatilhoParams{TenantID: a.TenantID, Gatilho: string(a.Gatilho)})
	if err != nil {
		return fmt.Errorf("regras do gatilho: %w", err)
	}
	if len(regras) == 0 {
		return nil
	}
	conv, err := conversa.VerConversa(ctx, m.pool, a.TenantID, a.Fato.ConversaID)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("conversa do fato: %w", err)
	}
	ids, err := casaram(regras, conv, a.Fato)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		return criarExecucoes(ctx, tx, a.TenantID, a.Fato, ids)
	})
}

func casaram(regras []db.RegrasAtivasPorGatilhoRow, conv conversa.Resumo, f gatilho.Fato) ([]pgtype.UUID, error) {
	var ids []pgtype.UUID
	for _, r := range regras {
		var g Regra
		if err := decodificar(r.ConfigGatilho, r.Condicoes, r.Acoes, &g.ConfigGatilho, &g.Condicoes, &g.Acoes); err != nil {
			return nil, fmt.Errorf("regra %s: %w", r.ID, err)
		}
		if passa(g.ConfigGatilho, g.Condicoes, conv, f) {
			ids = append(ids, r.ID)
		}
	}
	return ids, nil
}

// criarExecucoes grava uma execução por regra e o job dela na mesma transação; a chave do evento barra a repetição.
func criarExecucoes(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, f gatilho.Fato, regras []pgtype.UUID) error {
	q := db.New(tx)
	var jobs []river.InsertManyParams
	for _, r := range regras {
		id, err := q.InserirExecucao(ctx, db.InserirExecucaoParams{TenantID: tenantID, RegraID: r, ChaveEvento: f.Chave, ConversaID: f.ConversaID})
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return fmt.Errorf("gravar execução: %w", err)
		}
		jobs = append(jobs, river.InsertManyParams{Args: ExecutarArgs{TenantID: tenantID, ExecucaoID: id}})
	}
	return enfileirar(ctx, tx, jobs)
}

// fila só insere jobs (sem pool): o job nasce na transação da execução.
var fila = sync.OnceValues(func() (*river.Client[pgx.Tx], error) {
	return river.NewClient(riverpgxv5.New(nil), &river.Config{})
})

func enfileirar(ctx context.Context, tx pgx.Tx, jobs []river.InsertManyParams) error {
	if len(jobs) == 0 {
		return nil
	}
	cliente, err := fila()
	if err != nil {
		return fmt.Errorf("cliente da fila: %w", err)
	}
	if _, err := cliente.InsertManyTx(ctx, tx, jobs); err != nil {
		return fmt.Errorf("enfileirar execuções: %w", err)
	}
	return nil
}
