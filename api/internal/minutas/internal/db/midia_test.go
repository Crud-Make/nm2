package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

func novaMidia(t *testing.T, q *db.Queries, e escritorio, origem string) db.ArquivoMinuta {
	t.Helper()
	arq, err := q.CriarArquivo(t.Context(), db.CriarArquivoParams{TenantID: e.tenant, ContatoID: e.contato,
		Tipo: "processo", Origem: texto(origem), NomeArquivo: "audiencia." + origem, Mime: "audio/mpeg", Tamanho: 1,
		Sha256: origem, CriadoPor: e.usuario})
	if err != nil {
		t.Fatal(err)
	}
	return arq
}

func segundos(n int32) pgtype.Int4 { return pgtype.Int4{Int32: n, Valid: true} }

func TestDuracaoNegativaBarra(t *testing.T) {
	tx, a, _ := prepararTx(t)
	arq := novaMidia(t, db.New(tx), a, "audio")
	codigo := violacao(t, tx, func(q *db.Queries) error {
		_, err := q.GravarDuracao(t.Context(), db.GravarDuracaoParams{DuracaoSeg: segundos(-1), TenantID: a.tenant, ID: arq.ID})
		return err
	})
	if codigo != "23514" {
		t.Errorf("duração negativa: esperava CHECK (23514), veio %q", codigo)
	}
}

func TestDuracaoSoDoProprioTenantEEmExtraindo(t *testing.T) {
	q, a, b := preparar(t)
	ctx := t.Context()
	arq := novaMidia(t, q, a, "video")
	_, err := q.GravarDuracao(ctx, db.GravarDuracaoParams{DuracaoSeg: segundos(60), TenantID: b.tenant, ID: arq.ID})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B gravou duração no arquivo de A: %v", err)
	}
	gravado, err := q.GravarDuracao(ctx, db.GravarDuracaoParams{DuracaoSeg: segundos(4320), TenantID: a.tenant, ID: arq.ID})
	if err != nil || gravado.DuracaoSeg.Int32 != 4320 {
		t.Fatalf("A grava a própria duração: %+v %v", gravado.DuracaoSeg, err)
	}
	pronto, err := q.MarcarExtracao(ctx, db.MarcarExtracaoParams{Estado: "pronto", Texto: "Bom dia.", TenantID: a.tenant, ID: arq.ID})
	if err != nil || pronto.DuracaoSeg.Int32 != 4320 || pronto.Texto != "Bom dia." {
		t.Fatalf("transcrição concluída guarda texto e duração: %+v %v", pronto, err)
	}
	_, err = q.GravarDuracao(ctx, db.GravarDuracaoParams{DuracaoSeg: segundos(1), TenantID: a.tenant, ID: arq.ID})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("duração regravada depois de pronto: %v", err)
	}
	docs, err := q.ListarDocumentosContato(ctx, db.ListarDocumentosContatoParams{TenantID: a.tenant, ContatoID: a.contato})
	if err != nil || len(docs) != 1 || docs[0].DuracaoSeg.Int32 != 4320 || docs[0].Origem.String != "video" {
		t.Errorf("a lista devolve origem e duração: %+v %v", docs, err)
	}
}

func TestDuracaoSoEmMidia(t *testing.T) {
	q, a, _ := preparar(t)
	pdf := novaMidia(t, q, a, "pdf")
	_, err := q.GravarDuracao(t.Context(), db.GravarDuracaoParams{DuracaoSeg: segundos(60), TenantID: a.tenant, ID: pdf.ID})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("PDF ganhou duração: %v", err)
	}
}
