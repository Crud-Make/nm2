package producao

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/producao/internal/db"
)

// Busca híbrida do acervo (spec 054, item 3): limiar do vetor igual ao da base de conhecimento (spec 022).
const (
	limiarLegislacao   = 0.40
	prazoEmbedPergunta = 15 * time.Second
)

// EventoConsultada sai a cada consulta do agente, só com a norma do melhor artigo, quantos e se achou, sem a pergunta (spec 054, "Eventos").
const EventoConsultada = "legislacao.consultada.v1"

var eventoConsultada = eventos.Declarar(EventoConsultada)

// Embedder gera o vetor de cada texto; *embedding.OpenAI cumpre.
type Embedder interface {
	Embedar(ctx context.Context, textos []string) (embedding.Resultado, error)
}

// Acervo é o acervo de legislação da plataforma, lido pelo agente e pela Fundamentação (spec 054).
type Acervo struct {
	pool *pgxpool.Pool
	emb  Embedder
}

// NovoAcervo liga o acervo ao banco e ao provedor de embedding; emb nil busca só por palavra.
func NovoAcervo(pool *pgxpool.Pool, emb Embedder) *Acervo {
	return &Acervo{pool: pool, emb: emb}
}

// ArtigoAchado é um artigo devolvido pela busca, com a fonte oficial.
type ArtigoAchado struct {
	Norma    string
	Numero   string
	Texto    string
	URLFonte string
	normaID  pgtype.UUID
}

// Buscar devolve até limite artigos por RRF de palavra e sentido; sem chave ou com o provedor fora, só por palavra (item 7).
func (a *Acervo) Buscar(ctx context.Context, pergunta, norma string, limite int) ([]ArtigoAchado, error) {
	return buscarArtigos(ctx, a.pool, pergunta, norma, vetorDa(ctx, a.emb, pergunta), limite)
}

// buscarArtigos é a busca híbrida no banco dado; a Fundamentação (item 8) e o agente usam a mesma. A pergunta só vai ao banco: o
// que sai para o provedor é o texto que virou o vetor.
func buscarArtigos(ctx context.Context, banco Banco, pergunta, norma string, vetor pgtype.Text, limite int) ([]ArtigoAchado, error) {
	linhas, err := db.New(banco).BuscarArtigos(ctx, db.BuscarArtigosParams{
		Pergunta: pergunta, Norma: textoOuNulo(strings.TrimSpace(norma)), Embedding: vetor,
		ModeloEmbedding: embedding.Modelo, Limiar: limiarLegislacao, Limite: int32(max(1, min(limite, maxArtigos))),
	})
	if err != nil {
		return nil, fmt.Errorf("buscar artigos: %w", err)
	}
	achados := make([]ArtigoAchado, 0, len(linhas))
	for _, l := range linhas {
		achados = append(achados, ArtigoAchado{Norma: l.Norma, Numero: l.Numero, Texto: l.Texto, URLFonte: l.UrlFonte, normaID: l.NormaID})
	}
	return achados, nil
}

// Consultar é a busca do agente: publica legislacao.consultada.v1 pelo outbox, exceto no ensaio (spec 027, cenário 9).
func (a *Acervo) Consultar(ctx context.Context, tenant pgtype.UUID, pergunta, norma string, limite int, ensaio bool) ([]ArtigoAchado, error) {
	achados, err := a.Buscar(ctx, pergunta, norma, limite)
	if err != nil || ensaio {
		return achados, err
	}
	dados := eventos.Dados{"artigos": strconv.Itoa(len(achados)), "resultado": "nao_achou"}
	if len(achados) > 0 {
		dados["resultado"] = "achou"
		dados.ComID("normaId", achados[0].normaID)
	}
	err = pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: eventoConsultada, Chave: rand.Text(), Dados: dados})
	})
	if err != nil {
		slog.WarnContext(ctx, "producao: publicar consulta à legislação", "erro", err)
	}
	return achados, nil
}

// vetorDa embeda a pergunta fora de transação; falha vira busca só por palavra, nunca erro.
func vetorDa(ctx context.Context, emb Embedder, pergunta string) pgtype.Text {
	if emb == nil {
		return pgtype.Text{}
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoEmbedPergunta)
	defer cancelar()
	r, err := emb.Embedar(ctx, []string{pergunta})
	if err != nil || len(r.Vetores) != 1 {
		slog.WarnContext(ctx, "producao: embedding da pergunta, busca só por palavra", "erro", err)
		return pgtype.Text{}
	}
	return pgtype.Text{String: vetorTexto(r.Vetores[0]), Valid: true}
}

// vetorTexto escreve o vetor no formato de entrada do pgvector ('[0.1,0.2]').
func vetorTexto(v []float32) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, x := range v {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(float64(x), 'g', -1, 32))
	}
	b.WriteByte(']')
	return b.String()
}
