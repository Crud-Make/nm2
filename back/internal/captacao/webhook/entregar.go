package webhook

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// Fila é a fila separada do River: destino lento não segura os jobs da Meta.
const Fila = "webhook"

// esperas entre as tentativas (item 10): 1 min, 5 min, 30 min, 2 h, 6 h e 12 h.
var esperas = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 6 * time.Hour, 12 * time.Hour}

// EntregarArgs é o job de uma entrega; o corpo fica na tabela, o job só aponta.
type EntregarArgs struct {
	TenantID  string `json:"tenantId"`
	EntregaID string `json:"entregaId"`
}

// Kind identifica o job no River.
func (EntregarArgs) Kind() string { return "webhook.entregar" }

// InsertOpts põe o job na fila do webhook com a primeira tentativa mais as seis novas.
func (EntregarArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: Fila, MaxAttempts: len(esperas) + 1}
}

// Entregador é o worker do River que faz o POST.
type Entregador struct {
	river.WorkerDefaults[EntregarArgs]
	m *Modulo
}

// NewEntregador recebe o módulo, dono do cliente HTTP e da cifra.
func NewEntregador(m *Modulo) *Entregador { return &Entregador{m: m} }

// NextRetry segue a tabela de esperas, não o backoff padrão do River.
func (*Entregador) NextRetry(job *river.Job[EntregarArgs]) time.Time {
	return time.Now().Add(esperas[min(job.Attempt, len(esperas))-1])
}

// Timeout cobre o envio de 10 s e as gravações em volta.
func (*Entregador) Timeout(*river.Job[EntregarArgs]) time.Duration { return 30 * time.Second }

// Work aguenta rodar duas vezes: só entrega pendente sai, e a gravação só muda pendente.
func (w *Entregador) Work(ctx context.Context, job *river.Job[EntregarArgs]) error {
	var tenantID, id pgtype.UUID
	if tenantID.Scan(job.Args.TenantID) != nil || id.Scan(job.Args.EntregaID) != nil {
		return river.JobCancel(errors.New("job com id inválido"))
	}
	q := db.New(w.m.pool)
	e, err := q.EntregaWebhook(ctx, db.EntregaWebhookParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // destino apagado
	}
	if err != nil {
		return fmt.Errorf("ler entrega: %w", err)
	}
	if e.Status != "pendente" {
		return nil
	}
	d, err := q.DestinoWebhook(ctx, db.DestinoWebhookParams{TenantID: tenantID, ID: e.DestinoID})
	if err != nil {
		return wrap("ler destino", ignorarSumido(err))
	}
	if !d.Ativo {
		return nil // pausado: a entrega já está parada e volta ao reativar
	}
	segredos, err := w.m.segredos(tenantID, d)
	if err != nil {
		return w.m.pausar(ctx, tenantID, d.ID, d.Nome, "segredo ilegível; troque o segredo")
	}
	if !w.m.voo.pegar(d.ID) {
		return river.JobSnooze(esperaVaga)
	}
	defer w.m.voo.soltar(d.ID)
	r := w.m.postar(ctx, d.Url, e.IDEntrega.String(), int(e.Tentativas)+1, e.Corpo, segredos)
	return w.m.registrar(ctx, tenantID, e, r, job.Attempt >= job.MaxAttempts)
}

func ignorarSumido(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}

// registrar grava a tentativa; falha devolve erro para o River tentar de novo, menos na última.
func (m *Modulo) registrar(ctx context.Context, tenantID pgtype.UUID, e db.EntregaWebhookRow, r resultado, final bool) error {
	q := db.New(m.pool)
	status := pgtype.Int4{Int32: int32(r.statusHTTP), Valid: r.statusHTTP != 0} //nolint:gosec // status HTTP cabe em int32
	if r.ok() {
		_, err := q.MarcarEntregaEntregue(ctx, db.MarcarEntregaEntregueParams{StatusHttp: status, TenantID: tenantID, ID: e.ID})
		return wrap("marcar entregue", err)
	}
	slog.WarnContext(ctx, "webhook_saida.entrega_falhou", "tenant_id", tenantID.String(), "entrega_id", e.ID.String(), "status_http", r.statusHTTP)
	_, err := q.MarcarEntregaFalhou(ctx, db.MarcarEntregaFalhouParams{
		Final: final, StatusHttp: status, Erro: pgtype.Text{String: r.erro, Valid: true}, TenantID: tenantID, ID: e.ID,
	})
	if err != nil {
		return fmt.Errorf("marcar falhou: %w", err)
	}
	if err := m.pausarSeFalhando(ctx, tenantID, e.DestinoID, r.erro); err != nil {
		return err
	}
	if final {
		return nil
	}
	return errors.New("destino respondeu com falha: " + r.erro)
}
