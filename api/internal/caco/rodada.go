// Package caco é o Caco agindo sozinho (spec 078, "Agir sozinho"): a rodada periódica que olha o escritório,
// decide com o modelo e executa só as ações da lista permitida.
package caco

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Intervalo é de quanto em quanto a rodada roda (spec 078).
const Intervalo = 30 * time.Minute

// RodadaArgs é o job periódico caco.rodada.
type RodadaArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (RodadaArgs) Kind() string { return "caco.rodada" }

// RodadaPeriodica roda a cada 30 min; única por período para não empilhar rodadas.
func RodadaPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(Intervalo), func() (river.JobArgs, *river.InsertOpts) {
		return RodadaArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: Intervalo}}
	}, nil)
}

// Alvo é um tenant com o Caco ligado e dentro do horário, e quem recebe os avisos (responsável ou admin).
type Alvo struct {
	Tenant      pgtype.UUID
	Responsavel pgtype.UUID
}

// Acao é o que o Caco decidiu fazer; Chave (tipo:alvo:dia) impede repetir no mesmo dia.
type Acao struct {
	Tipo, Alvo, Resumo string
	Dados              json.RawMessage
}

// Chave é a chave de idempotência tipo:alvo:dia.
func (a Acao) Chave(dia time.Time) string {
	return a.Tipo + ":" + a.Alvo + ":" + dia.Format(time.DateOnly)
}

// Portas liga a rodada aos donos dos dados; cada função é de um módulo.
type Portas struct {
	// Alvos devolve os tenants ligados e dentro do horário agora.
	Alvos func(ctx context.Context, agora time.Time) ([]Alvo, error)
	// Contexto junta prazos, e-mails, pendências, tarefas, reuniões e memórias em texto para o modelo.
	Contexto func(ctx context.Context, a Alvo, agora time.Time) (string, error)
	// Registrar grava em caco_acoes; novo=false quando a chave já existia (não executa de novo).
	Registrar func(ctx context.Context, a Alvo, rodada pgtype.UUID, acao Acao, chave string) (id pgtype.UUID, novo bool, err error)
	// Executar faz a ação permitida (criar tarefa, registrar pendência; avisar só avisa) e guarda o que criou na ação id.
	Executar func(ctx context.Context, a Alvo, id pgtype.UUID, acao Acao) error
	// Avisar posta a mensagem do Caco, ligada à ação id, na conversa do responsável com o agente.
	Avisar func(ctx context.Context, a Alvo, id pgtype.UUID, texto string) error
	// TetoEstourado diz se o teto de IA do mês (023) acabou; SomarGasto soma o custo da chamada.
	TetoEstourado func(ctx context.Context, tenant pgtype.UUID) bool
	SomarGasto    func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// Rodada é o worker do job caco.rodada.
type Rodada struct {
	river.WorkerDefaults[RodadaArgs]
	Modelo ia.Modelo
	Portas
	Agora func() time.Time
}

// Work atende a interface do River.
func (r *Rodada) Work(ctx context.Context, _ *river.Job[RodadaArgs]) error {
	agora := time.Now()
	if r.Agora != nil {
		agora = r.Agora()
	}
	alvos, err := r.Alvos(ctx, agora)
	if err != nil {
		return fmt.Errorf("caco: alvos da rodada: %w", err)
	}
	for _, a := range alvos {
		if err := r.Rodar(ctx, a, agora); err != nil {
			// um tenant com falha não derruba os outros
			slog.ErrorContext(ctx, "caco: rodada do tenant", "erro", err)
		}
	}
	return nil
}
