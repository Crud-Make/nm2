package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// ExtrairArgs aponta o arquivo; o job relê a linha e não faz nada se ela já saiu de extraindo.
type ExtrairArgs struct {
	TenantID  string `json:"tenant_id"`
	ArquivoID string `json:"arquivo_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (ExtrairArgs) Kind() string { return "minutas.extrair" }

// Extrator é o worker do job minutas.extrair.
type Extrator struct {
	river.WorkerDefaults[ExtrairArgs]
	a *Arquivos
}

// NovoExtrator liga o worker aos arquivos guardados.
func NovoExtrator(a *Arquivos) *Extrator { return &Extrator{a: a} }

// Timeout cobre o OCR de um processo grande, página a página; cada comando ainda tem o próprio limite.
func (*Extrator) Timeout(*river.Job[ExtrairArgs]) time.Duration { return 3 * time.Hour }

// Work repete com o backoff do River quando a falha é do servidor; na última tentativa marca ilegível.
func (e *Extrator) Work(ctx context.Context, job *river.Job[ExtrairArgs]) error {
	var tenant, id pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || id.Scan(job.Args.ArquivoID) != nil {
		return river.JobCancel(errors.New("ids do job inválidos"))
	}
	q := db.New(e.a.pool)
	arq, err := q.AcharArquivo(ctx, db.AcharArquivoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && arq.Estado != arqExtraindo) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("buscar arquivo: %w", err)
	}
	r, err := e.extrair(ctx, arq)
	if errors.Is(err, exec.ErrNotFound) {
		// Repetir não traz o binário de volta: marca já e chama o suporte pela Central.
		slog.ErrorContext(ctx, "leitor de PDF ausente", "tenant_id", job.Args.TenantID, "arquivo_id", job.Args.ArquivoID, "erro", err)
		return e.semLeitor(ctx, arq)
	}
	if err != nil && job.Attempt < job.MaxAttempts {
		return err
	}
	if err != nil {
		slog.WarnContext(ctx, "extracao falhou", "tenant_id", job.Args.TenantID, "arquivo_id", job.Args.ArquivoID, "erro", err)
		r = extracao{estado: arqIlegivel, motivo: "não deu para ler o arquivo; envie de novo"}
	}
	return marcarArquivo(ctx, q, arq, r)
}

// extrair lê fora de transação: o poppler e o tesseract são chamadas externas.
func (e *Extrator) extrair(ctx context.Context, arq db.ArquivoMinuta) (extracao, error) {
	caminho := e.a.disco.caminho(arq.TenantID.String(), arq.ID.String())
	if arq.Origem.String == origemPrint && e.a.modulo != nil {
		return e.a.modulo.lerPrint(ctx, arq, caminho)
	}
	if arq.Mime == mimeDOCX {
		return lerDocx(caminho)
	}
	return lerPDF(ctx, caminho)
}

// marcarArquivo grava o resultado da extração ou da transcrição; sem linha, outro job já marcou.
func marcarArquivo(ctx context.Context, q *db.Queries, arq db.ArquivoMinuta, r extracao) error {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravarFalha)
	defer cancelar()
	// Marca antes de sair de extraindo: se a extração falhar no meio, o job repetido regrava a mesma marca.
	if r.trechoEscondido != "" {
		if _, err := q.MarcarTextoEscondido(ctx, db.MarcarTextoEscondidoParams{
			TrechoEscondido: r.trechoEscondido, TenantID: arq.TenantID, ID: arq.ID,
		}); err != nil {
			return fmt.Errorf("marcar texto escondido: %w", err)
		}
	}
	_, err := q.MarcarExtracao(ctx, db.MarcarExtracaoParams{
		Estado: r.estado, Texto: r.texto, Paginas: r.paginas, Motivo: r.motivo, TenantID: arq.TenantID, ID: arq.ID,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("marcar extração: %w", err)
	}
	slog.InfoContext(ctx, "arquivo extraido", "tenant_id", arq.TenantID.String(), "arquivo_id", arq.ID.String(),
		"estado", r.estado, "paginas", r.paginas, "texto_escondido", r.trechoEscondido != "")
	return nil
}

// motivoSemLeitor é o que o advogado lê no arquivo quando falta o poppler ou o tesseract no servidor.
const motivoSemLeitor = "o servidor está sem o leitor de PDF; o suporte foi avisado"

// semLeitor marca o arquivo ilegível e abre o aviso crítico na mesma transação (spec 013).
func (e *Extrator) semLeitor(ctx context.Context, arq db.ArquivoMinuta) error {
	return pgx.BeginFunc(ctx, e.a.pool, func(tx pgx.Tx) error {
		if err := marcarArquivo(ctx, db.New(tx), arq, extracao{estado: arqIlegivel, motivo: motivoSemLeitor}); err != nil {
			return err
		}
		if err := aviso.Abrir(ctx, tx, aviso.Novo{
			TenantID: arq.TenantID, Tipo: aviso.OcrIndisponivel, Gravidade: aviso.Critico, Titulo: "Leitor de PDF ausente",
			Corpo: "O servidor está sem o programa que lê PDF; os documentos enviados ficam ilegíveis até o suporte instalar.",
		}); err != nil {
			return fmt.Errorf("abrir aviso do leitor: %w", err)
		}
		return nil
	})
}
