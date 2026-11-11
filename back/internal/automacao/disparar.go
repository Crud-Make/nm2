package automacao

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/conversa"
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

// disparar separa pelo alvo do fato.
func (m *Modulo) disparar(ctx context.Context, a gatilho.DispararArgs) error {
	if a.Fato.Alvo() == gatilho.AlvoConversa {
		return m.dispararConversa(ctx, a)
	}
	return m.dispararTarefa(ctx, a)
}

// dispararConversa descarta o fato sem conversa, como antes da spec 055.
func (m *Modulo) dispararConversa(ctx context.Context, a gatilho.DispararArgs) error {
	if !a.Fato.ConversaID.Valid {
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
	al, ok, err := m.alvoDoFato(ctx, a.TenantID, a.Fato, regras)
	if err != nil || !ok {
		return err
	}
	var ids []pgtype.UUID
	for _, r := range regras {
		if passa(r.ConfigGatilho, r.Condicoes, al) {
			ids = append(ids, r.ID)
		}
	}
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		return criarExecucoes(ctx, tx, a.TenantID, a.Fato, ids)
	})
}

func decodificarAtivas(linhas []db.RegrasAtivasPorGatilhoRow) ([]Regra, error) {
	regras := make([]Regra, len(linhas))
	for i, r := range linhas {
		regras[i] = Regra{ID: r.ID, Nome: r.Nome}
		g := &regras[i]
		if err := decodificar(r.ConfigGatilho, r.Condicoes, r.Acoes, &g.ConfigGatilho, &g.Condicoes, &g.Acoes); err != nil {
			return nil, fmt.Errorf("regra %s: %w", r.ID, err)
		}
		if err := json.Unmarshal(r.Escopo, &g.Escopo); err != nil {
			return nil, fmt.Errorf("regra %s: ler escopo: %w", r.ID, err)
		}
	}
	return regras, nil
}

// alvoDoFato lê a conversa na hora e o texto da mensagem só se alguma regra o compara; ok false: conversa apagada.
func (m *Modulo) alvoDoFato(ctx context.Context, tenantID pgtype.UUID, f gatilho.Fato, regras []Regra) (alvo, bool, error) {
	conv, err := conversa.VerConversa(ctx, m.pool, tenantID, f.ConversaID)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return alvo{}, false, nil
	}
	if err != nil {
		return alvo{}, false, fmt.Errorf("conversa do fato: %w", err)
	}
	al := alvo{Canal: conv.Canal, Origem: conv.Origem, Etiquetas: conv.Etiquetas, FonteID: f.FonteID}
	if f.MensagemID.Valid && slices.ContainsFunc(regras, func(r Regra) bool { return olhaTexto(r.Condicoes) }) {
		if al.Texto, err = conversa.TextoDaMensagem(ctx, m.pool, tenantID, f.MensagemID); err != nil {
			return alvo{}, false, err
		}
	}
	return al, true, nil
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

func jobsDe(tenantID pgtype.UUID, execucoes []pgtype.UUID) []river.InsertManyParams {
	jobs := make([]river.InsertManyParams, len(execucoes))
	for i, id := range execucoes {
		jobs[i] = river.InsertManyParams{Args: ExecutarArgs{TenantID: tenantID, ExecucaoID: id}}
	}
	return jobs
}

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
