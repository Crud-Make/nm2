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
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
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

// Alvo é um tenant com o Caco ligado e dentro do horário, e quem recebe os avisos (responsável ou admin). Na voz, o
// Responsavel é quem fala e Papel o dele; sem Papel é a rodada, que não lê em nome de ninguém.
type Alvo struct {
	Tenant      pgtype.UUID
	Responsavel pgtype.UUID
	Papel       sessao.Papel
}

// Leitor é com que acesso o Caco lê as tarefas: o de quem fala ou, na rodada, o de ninguém (sem espaço privado).
func (a Alvo) Leitor() sessao.Identidade {
	if a.Papel == "" {
		return sessao.Identidade{TenantID: a.Tenant}
	}
	return sessao.Identidade{TenantID: a.Tenant, UsuarioID: a.Responsavel, Papel: a.Papel}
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

// Lancamento é uma ação com a chave que a deixa única. SoRegistrar guarda sem fazer: a marca de documento lido e a ação
// acima do teto, que só é proposta.
type Lancamento struct {
	Acao        Acao
	Chave       string
	SoRegistrar bool
}

// Portas liga a rodada aos donos dos dados; cada função é de um módulo.
type Portas struct {
	// Alvos devolve os tenants ligados e dentro do horário agora.
	Alvos func(ctx context.Context, agora time.Time) ([]Alvo, error)
	// Contexto junta prazos, e-mails, pendências, tarefas, reuniões e memórias em texto para o modelo.
	Contexto func(ctx context.Context, a Alvo, agora time.Time) (string, error)
	// Registrar grava só o aviso em caco_acoes; novo=false quando a chave já existia.
	Registrar func(ctx context.Context, a Alvo, rodada pgtype.UUID, acao Acao, chave string) (id pgtype.UUID, novo bool, err error)
	// Executar registra e faz as ações permitidas (criar tarefa, registrar pendência; avisar só avisa) numa transação só:
	// falhou uma, nenhuma fica e dá para tentar de novo. Devolve o id de cada uma; inválido, a chave já existia. Se a
	// primeira já existia, nada é feito.
	Executar func(ctx context.Context, a Alvo, rodada pgtype.UUID, ls []Lancamento) ([]pgtype.UUID, error)
	// Avisar posta a mensagem do Caco, ligada à ação id, na conversa do responsável com o agente.
	Avisar func(ctx context.Context, a Alvo, id pgtype.UUID, texto string) error
	// TetoEstourado diz se o teto de IA do mês (023) acabou; SomarGasto soma o custo da chamada.
	TetoEstourado func(ctx context.Context, tenant pgtype.UUID) bool
	SomarGasto    func(ctx context.Context, tenant pgtype.UUID, centavos float64)
	// Suspenso e TetoNivel são o freio e o teto de autonomia do Caco no tenant (spec 092); nil vale não suspenso, teto 2.
	Suspenso  func(ctx context.Context, tenant pgtype.UUID) (bool, error)
	TetoNivel func(ctx context.Context, tenant pgtype.UUID) (int16, error)
}

// suspenso diz se o Caco está parado no tenant; leitura que falhou conta como parado.
func (p Portas) suspenso(ctx context.Context, tenant pgtype.UUID) bool {
	if p.Suspenso == nil {
		return false
	}
	s, err := p.Suspenso(ctx, tenant)
	if err != nil {
		slog.WarnContext(ctx, "caco: ler suspensão", "tenant_id", tenant.String(), "erro", err)
	}
	return s || err != nil
}

// decidir diz o que fazer com a ação no tenant: executar, só propor ao responsável (nível acima do teto) ou nada
// (suspenso ou leitura falhou: o mais fechado).
func (p Portas) decidir(ctx context.Context, tenant pgtype.UUID, tipo string) (executa, propoe bool) {
	if p.suspenso(ctx, tenant) {
		return false, false
	}
	teto := int16(2)
	if p.TetoNivel != nil {
		t, err := p.TetoNivel(ctx, tenant)
		if err != nil {
			return false, true
		}
		teto = t
	}
	if int16(nivelDe(tipo)) <= teto {
		return true, false
	}
	return false, true
}

// propor avisa o responsável do que o Caco faria, sem gravar no destino: ele decide e faz (spec 092, regra 3).
// shortcut: aviso em texto, sem cartão de aceite; vira cartão quando a rodada tiver conversa de pedido própria.
func (p Portas) propor(ctx context.Context, a Alvo, id pgtype.UUID, acao Acao) error {
	return p.Avisar(ctx, a, id, "Proposta para você decidir (não fiz nada): "+acao.Resumo)
}

func nivelDe(tipo string) int {
	for _, f := range Ferramentas {
		if f.Nome == tipo {
			return f.Nivel
		}
	}
	return 0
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
