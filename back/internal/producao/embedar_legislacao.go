package producao

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// AvisoSemChaveEmbedding é o erro_carga da norma gravada sem embedding: o que falta para a busca por sentido (item 7).
const AvisoSemChaveEmbedding = "Artigos gravados sem embedding: falta a chave da OpenAI na Central de chaves; a busca usa só palavras."

// hashTexto identifica o texto do artigo: igual ao da carga anterior, o embedding fica (spec 054, item 1).
func hashTexto(texto string) pgtype.Text {
	h := sha256.Sum256([]byte(texto))
	return pgtype.Text{String: hex.EncodeToString(h[:]), Valid: true}
}

// EmbedarNorma gera o embedding dos artigos sem vetor do modelo atual, em lotes, com a chave da plataforma (Q5).
// A chamada ao provedor roda sem transação aberta; cada lote grava logo depois.
func EmbedarNorma(ctx context.Context, pool *pgxpool.Pool, emb Embedder, norma pgtype.UUID) error {
	if emb == nil {
		return embedding.ErrSemChave
	}
	q := db.New(pool)
	pendentes, err := q.ArtigosSemEmbedding(ctx, db.ArtigosSemEmbeddingParams{NormaID: norma, ModeloEmbedding: embedding.Modelo})
	if err != nil {
		return fmt.Errorf("artigos sem embedding: %w", err)
	}
	for ini := 0; ini < len(pendentes); ini += embedding.LoteMaximo {
		lote := pendentes[ini:min(ini+embedding.LoteMaximo, len(pendentes))]
		textos := make([]string, len(lote))
		for i, a := range lote {
			textos[i] = a.Texto
		}
		r, err := emb.Embedar(ctx, textos)
		if err != nil {
			return fmt.Errorf("embedar artigos: %w", err)
		}
		if len(r.Vetores) != len(lote) {
			return errors.New("embedar artigos: provedor devolveu número de vetores diferente")
		}
		for i, a := range lote {
			err := q.GravarEmbeddingArtigo(ctx, db.GravarEmbeddingArtigoParams{ID: a.ID, Embedding: vetorTexto(r.Vetores[i]), ModeloEmbedding: embedding.Modelo})
			if err != nil {
				return fmt.Errorf("gravar embedding: %w", err)
			}
		}
	}
	return nil
}

// registrarErroCarga guarda o motivo na norma para o painel da plataforma; os artigos anteriores ficam (item 2).
func registrarErroCarga(ctx context.Context, pool *pgxpool.Pool, id pgtype.UUID, motivo string) {
	if err := db.New(pool).MarcarErroCarga(ctx, db.MarcarErroCargaParams{ID: id, Erro: motivo}); err != nil {
		slog.WarnContext(ctx, "producao: registrar erro da carga", "erro", err)
	}
}

// motivoDaFalha é o texto do painel: nunca a chave nem o corpo da resposta do provedor.
func motivoDaFalha(err error) string {
	switch {
	case errors.Is(err, embedding.ErrSemChave):
		return AvisoSemChaveEmbedding
	case errors.Is(err, ErrSemArtigos):
		return "A fonte mudou de formato: nenhum artigo reconhecido. A carga anterior foi mantida."
	case errors.Is(err, embedding.ErrIndisponivel):
		return "O provedor de embedding não respondeu; os artigos ficaram sem vetor e entram na próxima carga."
	}
	return "A carga falhou e a anterior foi mantida: " + cortar(err.Error(), 300)
}
