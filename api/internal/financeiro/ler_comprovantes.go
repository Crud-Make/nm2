package financeiro

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Item 23 da spec 038-D, a cada 10 min (Thiago, 13/12/2026: "a IA já pega"), até 40 imagens por escritório e 120 por rodada (o teto do NM ONE).
const (
	intervaloLeitura = 10 * time.Minute
	imagensPorTenant = 40
	imagensPorRodada = 120
	imagensListadas  = 4000 // escritório com teto estourado é pulado em Go: a lista não pode parar nos 120
	maximoImagem     = 10 << 20
	prazoLeitura     = 90 * time.Second
)

// Resultados da leitura gravados em leituras_comprovante.
const (
	lidaComprovante    = "comprovante"
	lidaNaoComprovante = "nao_comprovante"
	lidaFalha          = "falha"
)

// errParar encerra a rodada sem erro e sem marcar a imagem: chave recusada ou provedor fora do ar, a próxima rodada
// tenta de novo. Devolver erro faria o River repetir em cima da periódica.
var errParar = errors.New("financeiro: rodada parada")

// Arquivos lê o arquivo de uma mídia (o módulo midia).
type Arquivos interface {
	Ler(tenant, id pgtype.UUID, maximo int64) ([]byte, error)
}

// LeituraIA é o provedor da decisão 010, a chave da Central (spec 025) e o teto do mês (spec 023), montados no cmd/nm.
type LeituraIA struct {
	Modelo    ia.Modelo
	TemChave  func(ctx context.Context) bool
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
	Arquivos  Arquivos
}

// LerComprovantesArgs é o job periódico ler-comprovantes (substitui o pg_cron + ia-ler-comprovantes do NM ONE).
type LerComprovantesArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (LerComprovantesArgs) Kind() string { return "ler-comprovantes" }

// LeitorDeComprovantes é o worker do job.
type LeitorDeComprovantes struct {
	river.WorkerDefaults[LerComprovantesArgs]
	pool *pgxpool.Pool
	ia   LeituraIA
}

// NewLeitorDeComprovantes liga o worker ao banco e ao provedor.
func NewLeitorDeComprovantes(pool *pgxpool.Pool, l LeituraIA) *LeitorDeComprovantes {
	return &LeitorDeComprovantes{pool: pool, ia: l}
}

// LeituraPeriodica roda a cada intervaloLeitura; o unique por período impede duas rodadas na mesma janela.
func LeituraPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(intervaloLeitura), func() (river.JobArgs, *river.InsertOpts) {
		return LerComprovantesArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: intervaloLeitura}}
	}, nil)
}

// Timeout cobre a rodada inteira: cada imagem tem o próprio prazo.
func (w *LeitorDeComprovantes) Timeout(*river.Job[LerComprovantesArgs]) time.Duration {
	return 30 * time.Minute
}

// Work lê as imagens novas; sem chave da IA não lê nada e diz isso no log, sem falhar o job.
func (w *LeitorDeComprovantes) Work(ctx context.Context, _ *river.Job[LerComprovantesArgs]) error {
	if w.ia.Modelo == nil || !w.ia.TemChave(ctx) {
		slog.WarnContext(ctx, "financeiro: ler-comprovantes sem chave da IA; nenhuma imagem lida, cadastre em Configurações, Chaves")
		return nil
	}
	imgs, err := db.New(w.pool).ImagensParaLer(ctx, db.ImagensParaLerParams{PorTenant: imagensPorTenant, Teto: imagensListadas})
	if err != nil {
		return fmt.Errorf("imagens para ler: %w", err)
	}
	contagem := map[string]int{}
	estourados := map[pgtype.UUID]bool{}
	for _, img := range imgs {
		if contagem[lidaComprovante]+contagem[lidaNaoComprovante]+contagem[lidaFalha] >= imagensPorRodada {
			break
		}
		if estourados[img.TenantID] || w.ia.Estourado(ctx, img.TenantID) {
			estourados[img.TenantID] = true
			continue
		}
		resultado, err := w.lerEGravar(ctx, img)
		if errors.Is(err, errParar) {
			break
		}
		if err != nil {
			return err
		}
		contagem[resultado]++
	}
	// Só contagens: nada da imagem, do valor ou do pagador vai ao log.
	slog.InfoContext(ctx, "financeiro: comprovantes lidos", "comprovantes", contagem[lidaComprovante],
		"nao_comprovantes", contagem[lidaNaoComprovante], "falhas", contagem[lidaFalha], "encontradas", len(imgs))
	return nil
}

// lerEGravar chama o provedor fora de transação e grava o comprovante e a marca de lida juntos.
func (w *LeitorDeComprovantes) lerEGravar(ctx context.Context, img db.ImagensParaLerRow) (string, error) {
	lido, err := w.ler(ctx, img)
	if err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if lido.resultado == lidaComprovante {
			if err := q.RegistrarComprovante(ctx, lido.paraGravar(img)); err != nil {
				return fmt.Errorf("registrar comprovante: %w", err)
			}
		}
		return q.MarcarImagemLida(ctx, db.MarcarImagemLidaParams{TenantID: img.TenantID, MensagemID: img.MensagemID, Resultado: lido.resultado})
	})
	if err != nil {
		return "", fmt.Errorf("gravar leitura: %w", err)
	}
	if lido.resultado == lidaComprovante {
		w.baixarSozinho(ctx, img)
	}
	return lido.resultado, nil
}

// baixarSozinho confirma o comprovante sem a pessoa quando há certeza (BaixaAutomatica); falhou, fica para confirmar.
func (w *LeitorDeComprovantes) baixarSozinho(ctx context.Context, img db.ImagensParaLerRow) {
	b, err := db.New(w.pool).BaixaAutomatica(ctx, db.BaixaAutomaticaParams{TenantID: img.TenantID, MensagemID: img.MensagemID})
	if errors.Is(err, pgx.ErrNoRows) {
		return
	}
	if err == nil {
		_, err = ConfirmarComprovante(ctx, w.pool, sessao.Identidade{TenantID: img.TenantID}, b.ComprovanteID, Escolha{Parcela: b.ParcelaID})
	}
	if _, ok := errors.AsType[*ErrDuvida](err); ok {
		slog.InfoContext(ctx, "financeiro: comprovante pode repetir um pagamento já confirmado; fica para confirmar")
		return
	}
	if err != nil {
		slog.WarnContext(ctx, "financeiro: baixa automática do comprovante falhou; fica para confirmar", "erro", err)
		return
	}
	slog.InfoContext(ctx, "financeiro: comprovante baixado sozinho")
}
