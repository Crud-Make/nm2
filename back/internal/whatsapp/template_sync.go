package whatsapp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/whatsapp/internal/db"
)

// frescorDaLista: a lista aberta pela tela só vai à Meta se a última leitura tem mais que isso (spec 009, item 4).
const frescorDaLista = 5 * time.Minute

// Templates é o espelho dos templates da Meta, o criar, o apagar e a consulta para o envio (spec 009).
type Templates struct {
	pool  *pgxpool.Pool
	envio *Envio
	agora func() time.Time
}

// NovoTemplates usa o envio para falar com a Graph API: mesmo token cifrado, mesmo cliente HTTP.
func NovoTemplates(pool *pgxpool.Pool, envio *Envio) *Templates {
	return &Templates{pool: pool, envio: envio, agora: time.Now}
}

var situacoes = map[string]string{
	"APPROVED": "aprovado", "PENDING": "em_analise", "IN_APPEAL": "em_analise", "REJECTED": "recusado",
	"PAUSED": "pausado", "DISABLED": "desativado", "PENDING_DELETION": "desativado",
}

var categorias = map[string]string{"UTILITY": "utilidade", "MARKETING": "marketing", "AUTHENTICATION": "autenticacao"}

// situacaoDa traduz o status da Meta; o que não conhecemos não pode ser enviado, então vale como desativado.
func situacaoDa(status string) string {
	if s, ok := situacoes[status]; ok {
		return s
	}
	return "desativado"
}

// Sincronizar lê a lista inteira na Meta e grava; só então marca como desativado o que sumiu. Nunca apaga.
func (t *Templates) Sincronizar(ctx context.Context, tenantID pgtype.UUID) error {
	conta, err := t.envio.conta(ctx, tenantID)
	if err != nil {
		return err
	}
	rodada := pgtype.Timestamptz{Time: t.agora(), Valid: true}
	lidos, err := t.envio.listarNaMeta(ctx, tenantID, conta)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) error {
		return espelhar(ctx, tx, tenantID, conta.wabaID, lidos, rodada)
	})
}

// espelhar grava a lista lida, desativa o que sumiu e, na mesma transação, abre o aviso dos recusados e fecha o
// dos que deixaram de ser recusados ou sumiram da Meta.
func espelhar(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, waba string, lidos []modeloMeta, rodada pgtype.Timestamptz) error {
	q := db.New(tx)
	linhas := make([]db.GravarTemplateRow, 0, len(lidos))
	for _, m := range lidos {
		l, err := gravarModelo(ctx, q, tenantID, waba, m, rodada)
		if err != nil {
			return err
		}
		linhas = append(linhas, l)
	}
	sumidos, err := q.DesativarSumidos(ctx, db.DesativarSumidosParams{TenantID: tenantID, WabaID: waba, RodadaDesde: rodada})
	if err != nil {
		return fmt.Errorf("desativar templates que sumiram: %w", err)
	}
	recusados, demais := separarRecusas(linhas)
	if err := avisarRecusas(ctx, tx, tenantID, recusados, append(demais, sumidos...)); err != nil {
		return err
	}
	slog.InfoContext(ctx, "templates sincronizados", "tenant_id", tenantID.String(), "lidos", len(lidos), "desativados", len(sumidos))
	return nil
}

// gravarModelo espelha uma variante; categoria desconhecida é ignorada (a Meta acrescenta sem avisar).
func gravarModelo(ctx context.Context, q *db.Queries, tenantID pgtype.UUID, waba string, m modeloMeta, rodada pgtype.Timestamptz) (db.GravarTemplateRow, error) {
	categoria, ok := categorias[m.Category]
	if !ok {
		return db.GravarTemplateRow{}, nil
	}
	componentes, err := json.Marshal(struct {
		ParameterFormat string          `json:"parameter_format,omitempty"`
		Components      json.RawMessage `json:"components"`
	}{m.ParameterFormat, componentesOuVazio(m.Components)})
	if err != nil {
		return db.GravarTemplateRow{}, fmt.Errorf("guardar componentes: %w", err)
	}
	motivo := pgtype.Text{String: m.RejectedReason, Valid: m.RejectedReason != "" && m.RejectedReason != "NONE"}
	linha, err := q.GravarTemplate(ctx, db.GravarTemplateParams{
		TenantID: tenantID, WabaID: waba, MetaID: m.ID, Nome: m.Name, Idioma: m.Language, Categoria: categoria,
		Situacao: situacaoDa(m.Status), MotivoRecusa: motivo, Componentes: componentes,
		ContratoHash: hashDoContrato(componentes), Rodada: rodada,
	})
	if err != nil {
		return db.GravarTemplateRow{}, fmt.Errorf("gravar template: %w", err)
	}
	return linha, nil
}

func componentesOuVazio(bruto json.RawMessage) json.RawMessage {
	if len(bruto) == 0 {
		return json.RawMessage("[]")
	}
	return bruto
}

// SincronizarArgs é o job periódico (30 min) que espelha os templates de todos os escritórios com conta.
type SincronizarArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (SincronizarArgs) Kind() string { return "whatsapp.sincronizar_templates" }

// SincronizadorDeTemplates é o worker do job whatsapp.sincronizar_templates.
type SincronizadorDeTemplates struct {
	river.WorkerDefaults[SincronizarArgs]
	templates *Templates
}

// NewSincronizador liga o worker aos templates.
func NewSincronizador(t *Templates) *SincronizadorDeTemplates {
	return &SincronizadorDeTemplates{templates: t}
}

// Work sincroniza um escritório por vez; a falha de um não impede os outros, e a próxima rodada tenta de novo.
func (w *SincronizadorDeTemplates) Work(ctx context.Context, _ *river.Job[SincronizarArgs]) error {
	canais, err := db.New(w.templates.pool).CanaisComToken(ctx)
	if err != nil {
		return fmt.Errorf("listar contas para templates: %w", err)
	}
	for _, c := range canais {
		if err := w.templates.Sincronizar(ctx, c.TenantID); err != nil {
			slog.WarnContext(ctx, "templates: sincronizar", "tenant_id", c.TenantID.String(), "erro", err)
		}
	}
	return nil
}

// SincronizarPeriodico roda a cada 30 min; único por período para não empilhar rodadas.
func SincronizarPeriodico() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(30*time.Minute), func() (river.JobArgs, *river.InsertOpts) {
		return SincronizarArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: 30 * time.Minute}}
	}, nil)
}
