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
	// folgaDoPasso é o maior passo começado no fim da rodada: 100 tarefas pedem ao ClickUp a privacidade, a tarefa de cima,
	// os comentários e os anexos de cada uma, a 90 pedidos por minuto (uns 5 min), mais o tempo de baixar os arquivos.
	folgaDoPasso = 10 * time.Minute
)

// errRodadaAcabou diz que a execução usou a rodada inteira e se adia para continuar do cursor.
var errRodadaAcabou = errors.New("rodada da importação acabou")

// ImportarClickUpArgs é o job tarefa.importar_clickup (spec 055-K, "Execução").
type ImportarClickUpArgs struct {
	TenantID     string `json:"tenantId"`
	ImportacaoID string `json:"importacaoId"`
}

// Kind identifica o job no River.
// O nome mudou na spec 102: a versão anterior, no ar por segundos no deploy ou depois de voltar o código, não conhece a
// prévia e gravaria tudo sem confirmação; com nome novo ela não pega estes jobs.
func (ImportarClickUpArgs) Kind() string { return "tarefa.importar_clickup_v2" }

// KindAliases roda também o que a versão anterior deixou na fila (essa rodada começa pela prévia).
func (ImportarClickUpArgs) KindAliases() []string { return []string{"tarefa.importar_clickup"} }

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
	mascara  clickup.Mascara
	fases    []faseImportacao
	pasta    PastaDoCliente
}

// NovoImportadorClickUp cria o worker; o token chega cifrado com o tenant como dado associado, os anexos vão para
// arq (midias) e todo texto lido passa por mascara, que tira as credenciais (spec 102, cenário 13): sem ela nada roda.
func NovoImportadorClickUp(b Transacional, arq Arquivos, c *cifra.Cifra, cliente NovoClienteClickUp, mascara clickup.Mascara) *ImportadorClickUp {
	return &ImportadorClickUp{banco: b, arquivos: arq, cifra: c, cliente: cliente, mascara: mascara, fases: []faseImportacao{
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

// ComPasta liga a porta da pasta do cliente (spec 100); sem ela a fase vinculos não liga nada.
func (i *ImportadorClickUp) ComPasta(p PastaDoCliente) *ImportadorClickUp {
	i.pasta = p
	return i
}

// Timeout cobre a rodada e o último passo dela.
func (*ImportadorClickUp) Timeout(*river.Job[ImportarClickUpArgs]) time.Duration {
	return rodadaImportacao + folgaDoPasso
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
	e.tentativa = job.Attempt
	return i.desfecho(ctx, job, e, i.rodarFases(ctx, e, time.Now().Add(rodadaImportacao)))
}

// rodarAteAcabar repete os passos da fase até ela dizer que acabou ou até a hora de adiar.
func rodarAteAcabar(ctx context.Context, e *execucao, f faseImportacao, ate time.Time) error {
	for {
		if time.Now().After(ate) {
			return errRodadaAcabou
		}
		if feito, err := f.rodar(ctx, e); err != nil || feito {
			return err
		}
	}
}

// rodarFases segue da fase do cursor; cada fase acabada grava o cursor no começo da seguinte.
// Sem a confirmação da pessoa só a prévia roda.
func (i *ImportadorClickUp) rodarFases(ctx context.Context, e *execucao, ate time.Time) error {
	if !e.confirmada {
		if e.cursor.Fase != fasePrevia { // o cursor de antes de haver prévia não vale: começa por ela
			e.comecarPrevia()
		}
		return rodarAteAcabar(ctx, e, faseImportacao{nome: fasePrevia, rodar: importarPrevia}, ate)
	}
	inicio := slices.IndexFunc(i.fases, func(f faseImportacao) bool { return f.nome == e.cursor.Fase })
	if e.cursor.Fase == faseFim {
		inicio = len(i.fases)
	}
	for n := max(inicio, 0); n < len(i.fases); n++ {
		if err := rodarAteAcabar(ctx, e, i.fases[n], ate); err != nil {
			return err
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
