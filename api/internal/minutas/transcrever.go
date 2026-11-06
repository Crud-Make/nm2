package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
)

// Motivos do ilegível do áudio e do vídeo (spec 056-C2), lidos pelo advogado na lista de documentos.
const (
	motivoLongo       = "áudio longo demais (máximo 2 h)"
	motivoSemAudio    = "o arquivo não tem áudio"
	motivoSemFala     = "não há fala no áudio"
	motivoTeto        = "teto de gasto da IA do mês atingido"
	motivoSemChave    = "a chave da OpenAI não está configurada ou foi recusada; confira na Central de chaves"
	motivoTranscricao = "o serviço de transcrição falhou; envie de novo"
)

// Transcritor é o provedor de transcrição (plataforma/transcricao); o teste usa um falso.
type Transcritor interface {
	Transcrever(ctx context.Context, nome string, audio []byte) (transcricao.Resultado, error)
}

// Teto é o gasto de IA do mês do escritório (spec 023), que mora no módulo agente.
type Teto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// TranscreverArgs aponta o áudio ou vídeo; o job relê a linha e não faz nada se ela já saiu de extraindo.
type TranscreverArgs struct {
	TenantID  string `json:"tenant_id"`
	ArquivoID string `json:"arquivo_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (TranscreverArgs) Kind() string { return "minutas.transcrever" }

// InsertOpts limita as tentativas: o provedor fora do ar tenta de novo algumas vezes; na última, o documento fica ilegível.
func (TranscreverArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 5} }

// Transcrevedor é o worker do job minutas.transcrever.
type Transcrevedor struct {
	river.WorkerDefaults[TranscreverArgs]
	a      *Arquivos
	t      Transcritor
	teto   Teto
	maximo float64 // duração máxima em segundos (2 h)
}

// NovoTranscrevedor liga o worker aos arquivos, ao provedor e ao teto de gasto.
func NovoTranscrevedor(a *Arquivos, t Transcritor, teto Teto) *Transcrevedor {
	return &Transcrevedor{a: a, t: t, teto: teto, maximo: (2 * time.Hour).Seconds()}
}

// Timeout cobre 2 h de áudio: silencedetect, conversão e 12 partes, cada uma com o prazo do provedor.
func (*Transcrevedor) Timeout(*river.Job[TranscreverArgs]) time.Duration { return 3 * time.Hour }

// Work transcreve; o arquivo original sai do disco quando o documento termina (pronto ou ilegível).
func (w *Transcrevedor) Work(ctx context.Context, job *river.Job[TranscreverArgs]) error {
	var tenant, id pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || id.Scan(job.Args.ArquivoID) != nil {
		return river.JobCancel(errors.New("ids do job inválidos"))
	}
	q := db.New(w.a.pool)
	arq, err := q.AcharArquivo(ctx, db.AcharArquivoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && arq.Estado != arqExtraindo) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("buscar arquivo: %w", err)
	}
	r, err := w.transcrever(ctx, q, arq)
	if err != nil && job.Attempt < job.MaxAttempts {
		return err
	}
	if err != nil {
		slog.WarnContext(ctx, "transcricao falhou", "tenant_id", job.Args.TenantID, "arquivo_id", job.Args.ArquivoID, "erro", err)
		r = ilegivelPor(motivoTranscricao)
	}
	if err := marcarArquivo(ctx, q, arq, r); err != nil {
		return err
	}
	return w.a.disco.apagar(arq.TenantID.String(), arq.ID.String())
}

func ilegivelPor(motivo string) extracao { return extracao{estado: arqIlegivel, motivo: motivo} }

// transcrever lê a mídia fora de transação: ffmpeg, ffprobe e o provedor são chamadas externas.
func (w *Transcrevedor) transcrever(ctx context.Context, q *db.Queries, arq db.ArquivoMinuta) (extracao, error) {
	caminho := w.a.disco.caminho(arq.TenantID.String(), arq.ID.String())
	s, err := sondar(ctx, caminho)
	if err != nil {
		return extracao{}, err
	}
	_, err = q.GravarDuracao(ctx, db.GravarDuracaoParams{DuracaoSeg: pgtype.Int4{Int32: int32(s.segundos), Valid: true}, TenantID: arq.TenantID, ID: arq.ID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return extracao{}, fmt.Errorf("gravar duração: %w", err)
	}
	if motivo, err := w.barrar(ctx, arq.TenantID, caminho, s); motivo != "" || err != nil {
		return ilegivelPor(motivo), err
	}
	return w.transcreverPartes(ctx, arq.TenantID, caminho)
}

// barrar devolve o motivo do ilegível que não chama o provedor (cenário 32, sem custo), ou vazio para seguir.
func (w *Transcrevedor) barrar(ctx context.Context, tenant pgtype.UUID, caminho string, s sondagem) (string, error) {
	switch {
	case s.segundos > w.maximo:
		return motivoLongo, nil
	case !s.audio:
		return motivoSemAudio, nil
	}
	silencio, err := soSilencio(ctx, caminho, s.segundos)
	switch {
	case err != nil:
		return "", err
	case silencio:
		return motivoSemFala, nil
	case w.teto.Estourado(ctx, tenant):
		return motivoTeto, nil
	}
	return "", nil
}

// transcreverPartes manda parte por parte, soma o custo e junta o texto na ordem.
func (w *Transcrevedor) transcreverPartes(ctx context.Context, tenant pgtype.UUID, caminho string) (extracao, error) {
	pasta, err := os.MkdirTemp("", "nm-minuta-midia-")
	if err != nil {
		return extracao{}, fmt.Errorf("pasta temporária: %w", err)
	}
	defer os.RemoveAll(pasta) //nolint:errcheck // limpeza do temporário
	partes, err := partir(ctx, caminho, pasta)
	if err != nil {
		return extracao{}, err
	}
	textos := make([]string, 0, len(partes))
	for _, p := range partes {
		texto, err := w.transcreverParte(ctx, tenant, p)
		if errors.Is(err, transcricao.ErrSemChave) {
			return ilegivelPor(motivoSemChave), nil
		}
		if err != nil {
			return extracao{}, err
		}
		if texto != "" {
			textos = append(textos, texto)
		}
	}
	if len(textos) == 0 {
		return ilegivelPor(motivoSemFala), nil
	}
	return extracao{estado: arqPronto, texto: strings.Join(textos, "\n\n")}, nil
}

func (w *Transcrevedor) transcreverParte(ctx context.Context, tenant pgtype.UUID, parte string) (string, error) {
	audio, err := lerParte(parte)
	if err != nil {
		return "", err
	}
	ctx, cancelar := context.WithTimeout(ctx, transcricao.PrazoChamada)
	defer cancelar()
	r, err := w.t.Transcrever(ctx, filepath.Base(parte), audio)
	if err != nil {
		return "", fmt.Errorf("transcrever parte: %w", err)
	}
	w.teto.Somar(ctx, tenant, r.CustoCentavos)
	return strings.TrimSpace(r.Texto), nil
}
