package processo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/gmail"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// Cota do Gmail é por usuário por minuto: páginas de 25 com pausa, e a cota estourada espera sem contar tentativa.
const (
	pausaPaginaGmail = 30 * time.Second
	esperaCotaGmail  = 2 * time.Minute
)

// HistoricoGmailArgs é o job que traz para a memória uma página dos e-mails dos últimos 90 dias (spec 086);
// cada página põe a próxima na fila, então a leitura anda em lotes de 25 sem estourar a cota do Google.
type HistoricoGmailArgs struct {
	TenantID string `json:"tenant_id"`
	Pagina   string `json:"pagina"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (HistoricoGmailArgs) Kind() string { return "processo.gmail_historico" }

// InsertOpts: uma página só na fila; 429 e 5xx voltam pela espera crescente do River.
func (HistoricoGmailArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 10, UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// HistoricoGmail é o worker do job processo.gmail_historico.
type HistoricoGmail struct {
	river.WorkerDefaults[HistoricoGmailArgs]
	modulo *Modulo
}

// NewHistoricoGmail liga o worker ao módulo.
func NewHistoricoGmail(m *Modulo) *HistoricoGmail { return &HistoricoGmail{modulo: m} }

// Work lê uma página fora de transação; a memória não duplica (o nome da fonte leva o id do Gmail).
func (w *HistoricoGmail) Work(ctx context.Context, j *river.Job[HistoricoGmailArgs]) error {
	return w.modulo.lerHistoricoGmail(ctx, j.Args)
}

func (m *Modulo) lerHistoricoGmail(ctx context.Context, a HistoricoGmailArgs) error {
	var tenant pgtype.UUID
	if err := tenant.Scan(a.TenantID); err != nil {
		return fmt.Errorf("tenant do histórico: %w", err)
	}
	if m.gmail == nil || m.memoria == nil {
		return nil
	}
	conta, err := db.New(m.pool).LerContaGmail(ctx, tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // desconectou no meio
	}
	if err != nil {
		return fmt.Errorf("ler conta do gmail: %w", err)
	}
	cx, err := m.caixaGmail(ctx, tenant, conta.TokenCifrado)
	if err != nil {
		return err
	}
	ids, proxima, err := cx.Antigos(ctx, a.Pagina)
	if errors.Is(err, gmail.ErrRevogado) {
		return river.JobCancel(err)
	}
	if errors.Is(err, gmail.ErrCota) {
		return river.JobSnooze(esperaCotaGmail)
	}
	if err != nil {
		return err
	}
	for _, id := range ids {
		e, err := cx.Mensagem(ctx, id)
		if errors.Is(err, gmail.ErrNaoEncontrado) {
			continue
		}
		if errors.Is(err, gmail.ErrCota) {
			return river.JobSnooze(esperaCotaGmail) // volta a página; o que já entrou na memória não duplica
		}
		if err != nil {
			return err // a página volta inteira; o que já entrou na memória não duplica
		}
		m.memoria(ctx, tenant, e)
	}
	if proxima == "" {
		slog.InfoContext(ctx, "histórico do gmail lido", "tenant_id", a.TenantID)
		return nil
	}
	if _, err := m.fila.Insert(ctx, HistoricoGmailArgs{TenantID: a.TenantID, Pagina: proxima},
		&river.InsertOpts{ScheduledAt: time.Now().Add(pausaPaginaGmail)}); err != nil {
		return fmt.Errorf("enfileirar próxima página do histórico: %w", err)
	}
	return nil
}

// iniciarHistoricoGmail põe a primeira página na fila uma vez por conta: a marca e o job nascem juntos.
// shortcut: SQL direto (sem sqlc) por ser uma linha do próprio módulo; vira query do sqlc se crescer.
func (m *Modulo) iniciarHistoricoGmail(ctx context.Context, tenant pgtype.UUID) error {
	if m.fila == nil || m.memoria == nil {
		return nil
	}
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE gmail_contas SET historico_em = now() WHERE tenant_id = $1 AND historico_em IS NULL`, tenant)
		if err != nil {
			return fmt.Errorf("marcar histórico do gmail: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		if _, err := m.fila.InsertTx(ctx, tx, HistoricoGmailArgs{TenantID: tenant.String()}, nil); err != nil {
			return fmt.Errorf("enfileirar histórico do gmail: %w", err)
		}
		return nil
	})
}
