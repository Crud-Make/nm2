package recrutamento

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

// Situações da avaliação (spec 048, tabela entrevistas).
const (
	avaliacaoPendente = "pendente"
	avaliacaoPronta   = "pronta"
	avaliacaoFalhou   = "falhou"
)

const (
	prazoAvaliacao      = 30 * time.Second
	tentativasAvaliacao = 3
)

var eventoAvaliada = eventos.Declarar("entrevista.avaliada.v1")

// limiteAvaliacao é o x-limites "20/h por tenant", contado também quando quem pede é o agente.
var limiteAvaliacao = limite.Novo(20, time.Hour)

// ErrLimite é o pedido acima do limite do tenant; Espera vai no Retry-After.
type ErrLimite struct{ Espera time.Duration }

func (e *ErrLimite) Error() string { return "recrutamento: limite de avaliações" }

// AvaliarArgs é o job que avalia a transcrição (regra 6); a recomendação nunca muda o status.
type AvaliarArgs struct {
	TenantID     string `json:"tenant_id"`
	EntrevistaID string `json:"entrevista_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (AvaliarArgs) Kind() string { return "recrutamento.avaliar_entrevista" }

// InsertOpts limita a 3 tentativas (cenários de falha da spec 048).
func (AvaliarArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: tentativasAvaliacao}
}

// Avaliador é o worker do job recrutamento.avaliar_entrevista.
type Avaliador struct {
	river.WorkerDefaults[AvaliarArgs]
	s *Servico
}

// NovoAvaliador liga o worker ao serviço.
func NovoAvaliador(s *Servico) *Avaliador { return &Avaliador{s: s} }

// Work avalia; erro do provedor deixa falhou à vista e devolve o erro para o River tentar de novo (cenário 13).
func (w *Avaliador) Work(ctx context.Context, job *river.Job[AvaliarArgs]) error {
	var tenant, id pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || id.Scan(job.Args.EntrevistaID) != nil {
		return river.JobCancel(errors.New("recrutamento.avaliar_entrevista: ids inválidos"))
	}
	err := w.s.AvaliarEntrevista(ctx, tenant, id)
	if err != nil {
		slog.WarnContext(ctx, "recrutamento: avaliação falhou", "tenant_id", tenant.String(), "tentativa", job.Attempt, "erro", err)
		if gravar := w.s.marcarFalhou(ctx, tenant, id); gravar != nil {
			return errors.Join(err, gravar)
		}
	}
	return err
}

// PedirAvaliacao põe a avaliação na fila na mesma transação que a marca pendente.
func (s *Servico) PedirAvaliacao(ctx context.Context, tenant, id pgtype.UUID) (Entrevista, error) {
	if esgotado, espera := limiteAvaliacao.Tentar(tenant.String()); esgotado {
		return Entrevista{}, &ErrLimite{Espera: espera}
	}
	if !id.Valid {
		return Entrevista{}, ErrNaoEncontrado
	}
	var e db.Entrevista
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		e, err = s.q.WithTx(tx).MarcarAvaliacaoPendente(ctx, db.MarcarAvaliacaoPendenteParams{TenantID: tenant, ID: id})
		if err != nil {
			return err
		}
		_, err = s.fila.InsertTx(ctx, tx, AvaliarArgs{TenantID: tenant.String(), EntrevistaID: id.String()}, nil)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		if _, achar := s.q.AcharEntrevista(ctx, db.AcharEntrevistaParams{TenantID: tenant, ID: id}); achar == nil {
			return Entrevista{}, ErrConflito // existe, mas sem transcrição
		}
		return Entrevista{}, ErrNaoEncontrado
	}
	if err != nil {
		return Entrevista{}, fmt.Errorf("pedir avaliação: %w", err)
	}
	return paraEntrevista(e), nil
}

// AvaliarEntrevista chama a IA fora de transação e grava a sugestão; não toca no status do candidato (cenário 11).
func (s *Servico) AvaliarEntrevista(ctx context.Context, tenant, id pgtype.UUID) error {
	e, err := s.q.AcharEntrevista(ctx, db.AcharEntrevistaParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && (e.SituacaoAvaliacao == avaliacaoPronta || !e.Transcricao.Valid) {
		return nil // apagada ou já avaliada: o job repetido não chama a IA de novo
	}
	if err != nil {
		return fmt.Errorf("achar entrevista: %w", err)
	}
	c, err := s.q.AcharCandidato(ctx, db.AcharCandidatoParams{TenantID: tenant, ID: e.CandidatoID})
	if err != nil {
		return fmt.Errorf("achar candidato: %w", err)
	}
	if s.teto.Estourado(ctx, tenant) {
		return river.JobCancel(errors.New("teto de IA do mês"))
	}
	ctxIA, cancelar := context.WithTimeout(ctx, prazoAvaliacao)
	defer cancelar()
	r, err := s.modelo.Conversar(ctxIA, pedidoAvaliacao(c.Vaga, e.Transcricao.String))
	s.teto.Somar(ctx, tenant, r.Uso.CustoCentavos)
	if errors.Is(err, ia.ErrChaveRecusada) || errors.Is(err, ia.ErrRecusado) {
		return river.JobCancel(fmt.Errorf("avaliar entrevista: %w", err)) // chave sem crédito (402) não melhora tentando
	}
	if err != nil {
		return fmt.Errorf("avaliar entrevista: %w", err) // 429, fora do ar ou timeout: o River tenta de novo
	}
	a, ok := lerAvaliacao(r.Texto)
	if !ok {
		return errors.New("avaliar entrevista: resposta fora do formato")
	}
	return s.gravarAvaliacao(ctx, tenant, e, a)
}

func (s *Servico) gravarAvaliacao(ctx context.Context, tenant pgtype.UUID, e db.Entrevista, a AvaliacaoEntrevista) error {
	bruto, err := json.Marshal(a)
	if err != nil {
		return fmt.Errorf("codificar avaliação: %w", err)
	}
	var nota pgtype.Numeric
	if err := nota.Scan(strconv.FormatFloat(a.NotaGeral, 'f', 1, 64)); err != nil {
		return fmt.Errorf("nota geral: %w", err)
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		_, err := s.q.WithTx(tx).GravarAvaliacao(ctx, db.GravarAvaliacaoParams{
			Avaliacao: bruto, NotaGeral: nota, Situacao: avaliacaoPronta, TenantID: tenant, ID: e.ID,
		})
		if err != nil {
			return err
		}
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{
			Nome: eventoAvaliada, Chave: e.ID.String(),
			Dados: eventos.Dados{"entrevistaId": e.ID.String(), "candidatoId": e.CandidatoID.String()},
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // avaliada por outro job enquanto isso
	}
	if err != nil {
		return fmt.Errorf("gravar avaliação: %w", err)
	}
	return nil
}

func (s *Servico) marcarFalhou(ctx context.Context, tenant, id pgtype.UUID) error {
	_, err := s.q.GravarAvaliacao(ctx, db.GravarAvaliacaoParams{Situacao: avaliacaoFalhou, TenantID: tenant, ID: id})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("marcar avaliação falhou: %w", err)
	}
	return nil
}

const instrucaoAvaliacao = `Você avalia a transcrição de uma entrevista de emprego para a equipe do escritório.
Responda só com um objeto JSON, sem texto fora dele, em português do Brasil, com os campos:
nota_geral, comunicacao, conhecimento_tecnico, postura, adequacao_vaga (números de 0 a 10, uma casa decimal),
pontos_fortes, pontos_fracos, perguntas_nao_respondidas (listas de frases curtas),
recomendacao ("contratar", "considerar" ou "nao_recomendado") e resumo (até 5 frases).
Você só sugere: quem aprova ou rejeita o candidato é uma pessoa.`

func pedidoAvaliacao(vaga, transcricao string) ia.Pedido {
	return ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucaoAvaliacao, MaxTokens: 2048, Mensagens: []ia.Mensagem{{
		Papel: ia.PapelUsuario, Texto: "Vaga: " + vaga + "\n\nTranscrição:\n" + transcricao,
	}}}
}

// lerAvaliacao aceita o JSON da regra 6, mesmo cercado por crases; nota fora de 0–10 ou recomendação fora da lista é formato ruim.
func lerAvaliacao(texto string) (AvaliacaoEntrevista, bool) {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return AvaliacaoEntrevista{}, false
	}
	var r struct {
		NotaGeral, Comunicacao, ConhecimentoTecnico, Postura, AdequacaoVaga *float64
		PontosFortes, PontosFracos, PerguntasNaoRespondidas                 []string
		Recomendacao, Resumo                                                string
	}
	dec := strings.NewReplacer("nota_geral", "NotaGeral", "conhecimento_tecnico", "ConhecimentoTecnico",
		"adequacao_vaga", "AdequacaoVaga", "pontos_fortes", "PontosFortes", "pontos_fracos", "PontosFracos",
		"perguntas_nao_respondidas", "PerguntasNaoRespondidas")
	if json.Unmarshal([]byte(dec.Replace(texto[ini:fim+1])), &r) != nil {
		return AvaliacaoEntrevista{}, false
	}
	notas := []*float64{r.NotaGeral, r.Comunicacao, r.ConhecimentoTecnico, r.Postura, r.AdequacaoVaga}
	for _, n := range notas {
		if n == nil || *n < 0 || *n > 10 {
			return AvaliacaoEntrevista{}, false
		}
	}
	switch r.Recomendacao {
	case "contratar", "considerar", "nao_recomendado":
	default:
		return AvaliacaoEntrevista{}, false
	}
	return AvaliacaoEntrevista{
		NotaGeral: *r.NotaGeral, Comunicacao: *r.Comunicacao, ConhecimentoTecnico: *r.ConhecimentoTecnico,
		Postura: *r.Postura, AdequacaoVaga: *r.AdequacaoVaga, PontosFortes: r.PontosFortes, PontosFracos: r.PontosFracos,
		Recomendacao: r.Recomendacao, Resumo: r.Resumo, PerguntasNaoRespondidas: r.PerguntasNaoRespondidas,
	}, true
}
