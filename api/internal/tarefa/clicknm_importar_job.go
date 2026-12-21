package tarefa

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

const (
	// tentativasImportacao: o ClickUp fora ou 5xx tenta de novo com espera crescente até 10 vezes (spec 055-K).
	tentativasImportacao = 10
	// rodadaImportacao é quanto uma execução do job trabalha antes de se adiar e liberar o worker; retoma do cursor.
	rodadaImportacao = 5 * time.Minute
)

// errRodadaAcabou diz que a execução usou a rodada inteira e se adia para continuar do cursor.
var errRodadaAcabou = errors.New("rodada da importação acabou")

// ImportarClickUpArgs é o job tarefa.importar_clickup (spec 055-K, "Execução").
type ImportarClickUpArgs struct {
	TenantID     string `json:"tenantId"`
	ImportacaoID string `json:"importacaoId"`
}

// Kind identifica o job no River.
func (ImportarClickUpArgs) Kind() string { return "tarefa.importar_clickup" }

// InsertOpts limita as tentativas do job.
func (ImportarClickUpArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: tentativasImportacao}
}

// NovoClienteClickUp cria o cliente do ClickUp com o token da importação (o servidor falso nos testes).
type NovoClienteClickUp func(token string) *clickup.Cliente

// ImportadorClickUp é o worker do job: roda as fases em ordem, retomando do cursor gravado.
type ImportadorClickUp struct {
	river.WorkerDefaults[ImportarClickUpArgs]
	banco    Transacional
	arquivos Arquivos
	cifra    *cifra.Cifra
	cliente  NovoClienteClickUp
	fases    []faseImportacao
	pasta    PastaDoCliente
}

// NovoImportadorClickUp cria o worker; o token chega cifrado com o tenant como dado associado e os anexos vão para
// arq (midias).
func NovoImportadorClickUp(b Transacional, arq Arquivos, c *cifra.Cifra, cliente NovoClienteClickUp) *ImportadorClickUp {
	return &ImportadorClickUp{banco: b, arquivos: arq, cifra: c, cliente: cliente, fases: []faseImportacao{
		{nome: faseEstrutura, rodar: importarEstrutura},
		{nome: faseCampos, rodar: importarCampos},
		{nome: faseTarefas, rodar: importarTarefas},
		{nome: faseLigacoes, rodar: importarLigacoes},
		{nome: faseComentarios, rodar: importarComentarios},
		{nome: faseTempo, rodar: importarTempo},
		{nome: faseMetas, rodar: importarMetas},
		{nome: faseVinculos, rodar: importarVinculos},
		{nome: faseDocs, rodar: importarDocs},
	}}
}

// ComPasta liga a porta da pasta do cliente (spec 096); sem ela a fase vinculos não liga nada.
func (i *ImportadorClickUp) ComPasta(p PastaDoCliente) *ImportadorClickUp {
	i.pasta = p
	return i
}

// Timeout cobre a rodada e a última chamada ao ClickUp dela.
func (*ImportadorClickUp) Timeout(*river.Job[ImportarClickUpArgs]) time.Duration {
	return rodadaImportacao + 2*time.Minute
}

// Work carrega a importação, roda as fases até o fim ou até a rodada acabar e trata o desfecho.
func (i *ImportadorClickUp) Work(ctx context.Context, job *river.Job[ImportarClickUpArgs]) error {
	e, err := i.carregar(ctx, job.Args)
	if errors.Is(err, errImportacaoParada) {
		return nil
	}
	if err != nil {
		return i.desfecho(ctx, job, e, err)
	}
	return i.desfecho(ctx, job, e, i.rodarFases(ctx, e, time.Now().Add(rodadaImportacao)))
}

// rodarFases segue da fase do cursor; cada fase acabada grava o cursor no começo da seguinte.
func (i *ImportadorClickUp) rodarFases(ctx context.Context, e *execucao, ate time.Time) error {
	inicio := slices.IndexFunc(i.fases, func(f faseImportacao) bool { return f.nome == e.cursor.Fase })
	if e.cursor.Fase == faseFim {
		inicio = len(i.fases)
	}
	for n := max(inicio, 0); n < len(i.fases); n++ {
		for feito := false; !feito; {
			if time.Now().After(ate) {
				return errRodadaAcabou
			}
			var err error
			if feito, err = i.fases[n].rodar(ctx, e); err != nil {
				return err
			}
		}
		seguinte := faseFim
		if n+1 < len(i.fases) {
			seguinte = i.fases[n+1].nome
		}
		if err := e.gravar(ctx, cursorImportacao{Fase: seguinte, Desde: e.cursor.Desde}, nil); err != nil {
			return err
		}
	}
	return nil
}
