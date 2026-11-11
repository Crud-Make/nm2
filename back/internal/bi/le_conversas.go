package bi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Item 12 da spec 039: a cada 15 min, até 250 mensagens novas, em lotes de 25 (uma instrução paga por lote).
const (
	intervaloLeitura   = 15 * time.Minute
	mensagensPorRodada = 250
	tamanhoDoLote      = 25
	// porTenantNaRodada: um lote por escritório e rodada; o teto estourado de um não trava os outros (QA, #222).
	porTenantNaRodada = tamanhoDoLote
	maxTokensFatos    = 2000
)

// errParar encerra a rodada sem erro: sem chave ou provedor fora do ar, a próxima rodada (15 min) tenta de novo e
// nada fica marcado como lido. Devolver erro faria o River repetir em cima da periódica.
var errParar = errors.New("bi: rodada parada")

// LerConversasArgs é o job periódico le-conversas (spec 039-B).
type LerConversasArgs struct{}

// Kind identifica o job no River.
func (LerConversasArgs) Kind() string { return "bi.le_conversas" }

// LeitorDeConversas é o worker; usa o provedor e o teto do módulo.
type LeitorDeConversas struct {
	river.WorkerDefaults[LerConversasArgs]
	m *Modulo
}

// NewLeitorDeConversas recebe o módulo do main.
func NewLeitorDeConversas(m *Modulo) *LeitorDeConversas { return &LeitorDeConversas{m: m} }

// LeituraPeriodica roda a leitura a cada 15 min; o unique por período impede duas rodadas na mesma janela.
func LeituraPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(intervaloLeitura), func() (river.JobArgs, *river.InsertOpts) {
		return LerConversasArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: intervaloLeitura}}
	}, nil)
}

// Work tira de 'novo' o que se resolveu e lê as mensagens novas, escritório por escritório.
func (l *LeitorDeConversas) Work(ctx context.Context, _ *river.Job[LerConversasArgs]) error {
	if err := l.m.resolverFatos(ctx); err != nil {
		return err
	}
	entradas, err := conversa.EntradasParaOBI(ctx, l.m.pool, porTenantNaRodada, mensagensPorRodada)
	if err != nil {
		return err
	}
	lidas := 0
	for _, grupo := range porTenant(entradas) {
		n, err := l.m.lerDoTenant(ctx, grupo)
		lidas += n
		if errors.Is(err, errParar) {
			break
		}
		if err != nil {
			return err
		}
	}
	slog.InfoContext(ctx, "bi.conversas_lidas", "mensagens", lidas, "pendentes", len(entradas)-lidas)
	return nil
}

// porTenant agrupa as entradas por escritório, mantendo a ordem de chegada dentro de cada um.
func porTenant(es []conversa.EntradaParaLer) [][]conversa.EntradaParaLer {
	var grupos [][]conversa.EntradaParaLer
	pos := map[pgtype.UUID]int{}
	for _, e := range es {
		i, ok := pos[e.TenantID]
		if !ok {
			i = len(grupos)
			pos[e.TenantID] = i
			grupos = append(grupos, nil)
		}
		grupos[i] = append(grupos[i], e)
	}
	return grupos
}

// lerDoTenant lê os lotes de um escritório; teto estourado pula o escritório sem marcar nada (a leitura volta quando
// o teto permitir).
func (m *Modulo) lerDoTenant(ctx context.Context, es []conversa.EntradaParaLer) (int, error) {
	tenant, lidas := es[0].TenantID, 0
	for ini := 0; ini < len(es); ini += tamanhoDoLote {
		if m.teto.Estourado(ctx, tenant) {
			slog.WarnContext(ctx, "bi: leitura de conversas parada pelo teto de gasto", "tenant_id", tenant.String())
			return lidas, nil
		}
		lote := es[ini:min(ini+tamanhoDoLote, len(es))]
		if err := m.lerLote(ctx, tenant, lote); err != nil {
			return lidas, err
		}
		lidas += len(lote)
	}
	return lidas, nil
}

// lerLote chama o provedor fora de transação e grava lidas e fatos juntos. Resposta fora do formato marca o lote
// como lido sem fato: reler o mesmo lote a cada 15 min só gastaria (o motivo fica no log).
func (m *Modulo) lerLote(ctx context.Context, tenant pgtype.UUID, lote []conversa.EntradaParaLer) error {
	r, err := m.modelo.Conversar(ctx, ia.Pedido{
		Modelo: ia.ModeloRapido, Estavel: instrucaoFatos, MaxTokens: maxTokensFatos,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: blocoDoLote(lote)}},
	})
	m.teto.Somar(ctx, tenant, r.Uso.CustoCentavos)
	switch {
	case errors.Is(err, ia.ErrChaveRecusada):
		slog.WarnContext(ctx, "bi: leitura de conversas sem chave da IA; cadastre em Configurações, Chaves")
		return errParar
	case errors.Is(err, ia.ErrIndisponivel):
		slog.WarnContext(ctx, "bi: provedor de IA fora do ar; a leitura volta na próxima rodada")
		return errParar
	case ctx.Err() != nil:
		return fmt.Errorf("ler lote: %w", ctx.Err())
	case err != nil:
		slog.WarnContext(ctx, "bi: lote recusado pelo provedor", "tenant_id", tenant.String(), "erro", err)
		return m.gravarLote(ctx, tenant, lote, nil)
	}
	fatos, ok := lerFatos(r.Texto, len(lote))
	if !ok {
		slog.WarnContext(ctx, "bi: resposta de fatos fora do formato", "tenant_id", tenant.String())
	}
	return m.gravarLote(ctx, tenant, lote, fatos)
}

// blocoDoLote numera as mensagens e tarja o dado pessoal; o texto vai cortado em 400 letras e nunca ao log.
func blocoDoLote(lote []conversa.EntradaParaLer) string {
	var b []byte
	for n, e := range lote {
		texto := []rune(tarjar(e.Texto, e.Nome))
		if len(texto) > 400 {
			texto = texto[:400]
		}
		if len(texto) == 0 {
			texto = []rune("(sem texto)")
		}
		b = fmt.Appendf(b, "%d. %s\n", n, string(texto))
	}
	return string(b)
}
