package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/transcricao"
)

// Motivos do ilegível do áudio e do vídeo (spec 056-C2), lidos pelo advogado na lista de documentos.
const (
	motivoLongo       = "áudio longo demais (máximo 2 h)"
	motivoSemAudio    = "o arquivo não tem áudio"
	motivoSemFala     = "não há fala no áudio"
	motivoTeto        = "teto de gasto da IA do mês atingido"
	motivoSemChave    = "a chave da OpenAI não está configurada ou foi recusada; confira na Central de chaves"
	motivoTranscricao = "o serviço de transcrição falhou; envie de novo"
	motivoSemDuracao  = "não foi possível ler a duração"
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

// prazoTranscrever cobre 2 h de áudio: o ffprobe, a decodificação do silencedetect, a conversão e as 12 partes, cada
// uma com o prazo do provedor, mais a folga para gravar.
const prazoTranscrever = tempoSondar + 2*tempoDecodificar + 12*transcricao.PrazoChamada + 5*time.Minute

// Timeout dá ao job o pior caso de 2 h de áudio.
func (*Transcrevedor) Timeout(*river.Job[TranscreverArgs]) time.Duration { return prazoTranscrever }

// Work transcreve; o arquivo original sai do disco quando o documento termina (pronto ou ilegível) ou já terminou.
func (w *Transcrevedor) Work(ctx context.Context, job *river.Job[TranscreverArgs]) error {
	var tenant, id pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || id.Scan(job.Args.ArquivoID) != nil {
		return river.JobCancel(errors.New("ids do job inválidos")) // sem ids válidos não há caminho de arquivo a apagar
	}
	q := db.New(w.a.pool)
	arq, err := q.AcharArquivo(ctx, db.AcharArquivoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && arq.Estado != arqExtraindo) {
		return w.a.disco.apagar(tenant.String(), id.String())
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
	motivo, err := w.barrar(ctx, q, arq, caminho)
	if motivo != "" || err != nil {
		return ilegivelPor(motivo), err
	}
	return w.transcreverPartes(ctx, q, arq, caminho)
}

// barrar devolve o motivo do ilegível que não chama o provedor (cenário 32, sem custo), ou vazio para seguir; a
// duração do cabeçalho vale, e sem ela (N/A) vale a decodificada, nunca o silêncio presumido.
func (w *Transcrevedor) barrar(ctx context.Context, q *db.Queries, arq db.ArquivoMinuta, caminho string) (string, error) {
	s, err := sondar(ctx, caminho)
	if err != nil {
		return "", err
	}
	if !s.audio {
		return motivoSemAudio, nil
	}
	if s.segundos > w.maximo {
		return motivoLongo, gravarDuracao(ctx, q, arq, s.segundos)
	}
	d, err := decodificar(ctx, caminho, w.maximo+1)
	if err != nil {
		return "", err
	}
	segundos := s.segundos
	if segundos == 0 {
		segundos = d.segundos
	}
	switch {
	case segundos <= 0:
		return motivoSemDuracao, nil
	case segundos > w.maximo:
		return motivoLongo, gravarDuracao(ctx, q, arq, segundos)
	case d.silencio >= segundos-1:
		return motivoSemFala, gravarDuracao(ctx, q, arq, segundos)
	}
	return "", gravarDuracao(ctx, q, arq, segundos)
}

// gravarDuracao guarda os segundos inteiros; sem linha, o documento já terminou e o job para no marcar.
func gravarDuracao(ctx context.Context, q *db.Queries, arq db.ArquivoMinuta, segundos float64) error {
	_, err := q.GravarDuracao(ctx, db.GravarDuracaoParams{DuracaoSeg: pgtype.Int4{Int32: int32(segundos), Valid: true}, TenantID: arq.TenantID, ID: arq.ID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("gravar duração: %w", err)
	}
	return nil
}
