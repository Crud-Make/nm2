package automacao

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/automacao/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// lote é o LIMIT das queries da varredura; página cheia quer dizer que pode haver mais.
const lote = 100

// VarrerArgs é o job periódico do gatilho "sem resposta há N horas" (item 5).
type VarrerArgs struct{}

// Kind identifica o job no River.
func (VarrerArgs) Kind() string { return "automacao.varrer_sem_resposta" }

// Varredor é o worker da varredura.
type Varredor struct {
	river.WorkerDefaults[VarrerArgs]
	m *Modulo
}

// NewVarredor recebe o módulo do main.
func NewVarredor(m *Modulo) *Varredor { return &Varredor{m: m} }

// Work percorre todas as regras ligadas de todos os escritórios por cursor, sem teto.
func (v *Varredor) Work(ctx context.Context, _ *river.Job[VarrerArgs]) error {
	return v.m.varrer(ctx, time.Now())
}

// VarreduraPeriodica roda a varredura a cada 5 min.
func VarreduraPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(5*time.Minute), func() (river.JobArgs, *river.InsertOpts) {
		return VarrerArgs{}, nil
	}, nil)
}

func (m *Modulo) varrer(ctx context.Context, agora time.Time) error {
	depois := pgtype.UUID{Valid: true}
	for {
		regras, err := db.New(m.pool).RegrasSemRespostaAtivas(ctx, depois)
		if err != nil {
			return fmt.Errorf("regras sem resposta: %w", err)
		}
		for _, r := range regras {
			if err := m.varrerRegra(ctx, r.TenantID, r.ID, agora); err != nil {
				return err
			}
		}
		if len(regras) < lote {
			return nil
		}
		depois = regras[len(regras)-1].ID
	}
}

// varrerRegra dispara a regra uma vez por âncora (a última mensagem real): mensagem nova rearma.
func (m *Modulo) varrerRegra(ctx context.Context, tenantID, regraID pgtype.UUID, agora time.Time) error {
	q := db.New(m.pool)
	regra, err := ver(ctx, q, tenantID, regraID)
	if errors.Is(err, ErrNaoEncontrada) {
		return nil
	}
	if err != nil {
		return err
	}
	p := db.ConversasSemRespostaParams{
		TenantID: tenantID, RegraID: regraID, Direcao: regra.ConfigGatilho.Direcao,
		Limite:   pgtype.Timestamptz{Time: agora.Add(-time.Duration(regra.ConfigGatilho.Horas) * time.Hour), Valid: true},
		CursorEm: pgtype.Timestamptz{Time: time.Unix(0, 0), Valid: true}, CursorID: pgtype.UUID{Valid: true},
	}
	for {
		conversas, err := q.ConversasSemResposta(ctx, p)
		if err != nil {
			return fmt.Errorf("conversas sem resposta: %w", err)
		}
		for _, c := range conversas {
			if err := m.dispararTempo(ctx, tenantID, regra, c); err != nil {
				return err
			}
		}
		if len(conversas) < lote {
			return nil
		}
		p.CursorEm, p.CursorID = conversas[len(conversas)-1].UltimaMensagemEm, conversas[len(conversas)-1].ID
	}
}

// dispararTempo registra a âncora mesmo sem casar as condições, para não reavaliar a mesma conversa a cada 5 min.
func (m *Modulo) dispararTempo(ctx context.Context, tenantID pgtype.UUID, regra Regra, c db.ConversasSemRespostaRow) error {
	conv, err := conversa.VerConversa(ctx, m.pool, tenantID, c.ID)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("conversa sem resposta: %w", err)
	}
	f := gatilho.Fato{Chave: c.ID.String() + "|" + c.Ancora.Time.UTC().Format(time.RFC3339Nano), ConversaID: c.ID}
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		_, err := db.New(tx).RegistrarDisparoTempo(ctx, db.RegistrarDisparoTempoParams{
			TenantID: tenantID, RegraID: regra.ID, ConversaID: c.ID, Ancora: c.Ancora,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("registrar disparo: %w", err)
		}
		if !passa(regra.ConfigGatilho, regra.Condicoes, conv, f) {
			return nil
		}
		return criarExecucoes(ctx, tx, tenantID, f, []pgtype.UUID{regra.ID})
	})
}
