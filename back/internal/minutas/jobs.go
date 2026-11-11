package minutas

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// tentativasGerar: o erro de banco tenta de novo poucas vezes; a falha da IA já vira falhou na primeira.
const tentativasGerar = 3

// GerarArgs é o job que escreve a minuta (spec 019).
type GerarArgs struct {
	TenantID string `json:"tenant_id"`
	MinutaID string `json:"minuta_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (GerarArgs) Kind() string { return "minutas.gerar" }

// InsertOpts limita as tentativas de todo job de geração.
func (GerarArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: tentativasGerar} }

// Gerador é o worker do job minutas.gerar.
type Gerador struct {
	river.WorkerDefaults[GerarArgs]
	modulo *Modulo
}

// NewGerador liga o worker ao módulo.
func NewGerador(m *Modulo) *Gerador { return &Gerador{modulo: m} }

// Work gera; na última tentativa, o erro que sobrou vira falhou para a minuta não ficar presa em gerando.
func (w *Gerador) Work(ctx context.Context, job *river.Job[GerarArgs]) error {
	var tenant, minuta pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || minuta.Scan(job.Args.MinutaID) != nil {
		return river.JobCancel(fmt.Errorf("minutas.gerar: ids inválidos"))
	}
	err := w.modulo.Gerar(ctx, tenant, minuta)
	if err != nil && job.Attempt >= job.MaxAttempts {
		return w.modulo.falhar(ctx, tenant, minuta, "Erro interno ao gerar a minuta; tente de novo.", ia.Uso{})
	}
	return err
}

// prazoGerar é o teto do job de geração: até três etapas (fatos, estrutura, redação), cada uma com o prazo da IA, e a
// folga; o padrão do River (1 min) cortava a redação longa no meio e a minuta ia para nova tentativa.
const prazoGerar = 3*ia.PrazoChamada + 30*time.Second

// Timeout dá ao job as três chamadas à IA mais a folga.
func (*Gerador) Timeout(*river.Job[GerarArgs]) time.Duration { return prazoGerar }

// ResponderArgs é o job que escreve a resposta do chat (spec 056, item 6); MensagemID é a resposta em respondendo.
type ResponderArgs struct {
	TenantID   string `json:"tenant_id"`
	MinutaID   string `json:"minuta_id"`
	MensagemID string `json:"mensagem_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (ResponderArgs) Kind() string { return "minutas.responder" }

// InsertOpts limita as tentativas como na geração.
func (ResponderArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: tentativasGerar}
}

// Respondedor é o worker do job minutas.responder.
type Respondedor struct {
	river.WorkerDefaults[ResponderArgs]
	modulo *Modulo
}

// NewRespondedor liga o worker ao módulo.
func NewRespondedor(m *Modulo) *Respondedor { return &Respondedor{modulo: m} }

// prazoResponder é o teto do job: a chamada à IA (ia.PrazoChamada) e a folga para ler o contexto e gravar; o padrão
// do River (1 min) cortaria a resposta antes do prazo da IA.
const prazoResponder = ia.PrazoChamada + 30*time.Second

// Timeout dá ao job o prazo da IA mais a folga.
func (*Respondedor) Timeout(*river.Job[ResponderArgs]) time.Duration { return prazoResponder }

// Work responde; na última tentativa, o erro que sobrou vira falhou para a conversa não ficar presa em respondendo.
func (w *Respondedor) Work(ctx context.Context, job *river.Job[ResponderArgs]) error {
	var tenant, minuta, mensagem pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || minuta.Scan(job.Args.MinutaID) != nil || mensagem.Scan(job.Args.MensagemID) != nil {
		return river.JobCancel(errors.New("minutas.responder: ids inválidos"))
	}
	err := w.modulo.Responder(ctx, tenant, minuta, mensagem)
	if err != nil && job.Attempt >= job.MaxAttempts {
		return w.modulo.falharResposta(ctx, tenant, minuta, mensagem, motivoRespostaInterno, ia.Uso{})
	}
	return err
}

// RevisarArgs é o job que revisa a peça (item 17); UsuarioID é quem enviou, o único que vê a revisão.
type RevisarArgs struct {
	TenantID  string `json:"tenant_id"`
	RevisaoID string `json:"revisao_id"`
	UsuarioID string `json:"usuario_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (RevisarArgs) Kind() string { return "minutas.revisar" }

// InsertOpts limita as tentativas como na geração.
func (RevisarArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: tentativasGerar}
}

// esperaExtracao: a peça ainda extrai; o job volta depois sem gastar tentativa.
const esperaExtracao = 15 * time.Second

// Revisor é o worker do job minutas.revisar.
type Revisor struct {
	river.WorkerDefaults[RevisarArgs]
	modulo *Modulo
}

// NewRevisor liga o worker ao módulo.
func NewRevisor(m *Modulo) *Revisor { return &Revisor{modulo: m} }

// Work espera a extração, revisa e, na última tentativa, põe a revisão em falhou para não ficar presa em revisando.
func (w *Revisor) Work(ctx context.Context, job *river.Job[RevisarArgs]) error {
	var tenant, id, usuario pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || id.Scan(job.Args.RevisaoID) != nil || usuario.Scan(job.Args.UsuarioID) != nil {
		return river.JobCancel(errors.New("minutas.revisar: ids inválidos"))
	}
	l, err := db.New(w.modulo.pool).AcharRevisao(ctx, db.AcharRevisaoParams{TenantID: tenant, ID: id, CriadoPor: usuario})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && l.RevisoesPeca.Estado != RevisaoRevisando) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("achar revisão: %w", err)
	}
	switch l.ArquivoMinuta.Estado {
	case arqExtraindo:
		return river.JobSnooze(esperaExtracao)
	case arqPronto:
		err = w.modulo.Revisar(ctx, l.RevisoesPeca, l.ArquivoMinuta)
	default:
		return w.modulo.falharRevisao(ctx, l.RevisoesPeca, motivoFalha("Não deu para ler a peça: "+l.ArquivoMinuta.Motivo), ia.Uso{})
	}
	if err != nil && job.Attempt >= job.MaxAttempts {
		return w.modulo.falharRevisao(ctx, l.RevisoesPeca, motivoRevisaoInterno, ia.Uso{})
	}
	return err
}
