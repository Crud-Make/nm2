package db_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

var origemPDF = pgtype.Text{String: "pdf", Valid: true}

func texto(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func TestOrigemSoNoProcessoEComValorConhecido(t *testing.T) {
	ctx := t.Context()
	tx, err := testebanco.Pool(t).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	e := novoEscritorio(t, tx)
	processo := func(origem pgtype.Text) db.CriarArquivoParams {
		return db.CriarArquivoParams{TenantID: e.tenant, ContatoID: e.contato, Tipo: "processo", Origem: origem,
			NomeArquivo: "d", Mime: "text/plain; charset=utf-8", Tamanho: 1, Sha256: "s", CriadoPor: e.usuario}
	}
	modelo := db.CriarArquivoParams{TenantID: e.tenant, Tipo: "modelo", Origem: origemPDF, NomeArquivo: "m.docx",
		Mime: "x", Tamanho: 1, Sha256: "m", CriadoPor: e.usuario}
	longo := processo(texto("texto"))
	longo.Titulo = texto(strings.Repeat("t", 161))
	comprido := processo(texto("link"))
	comprido.Url = texto("https://x.com/" + strings.Repeat("a", 2035))
	for nome, p := range map[string]db.CriarArquivoParams{
		"processo sem origem": processo(pgtype.Text{}), "origem desconhecida": processo(texto("youtube")),
		"modelo com origem": modelo, "titulo acima de 160": longo, "url acima de 2048": comprido,
	} {
		sp, err := tx.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.New(sp).CriarArquivo(ctx, p)
		if pg, ok := errors.AsType[*pgconn.PgError](err); !ok || pg.Code != "23514" {
			t.Errorf("%s: esperava CHECK (23514), veio %v", nome, err)
		}
		_ = sp.Rollback(ctx)
	}
	for _, origem := range []string{"pdf", "texto", "link", "audio", "video"} {
		p := processo(texto(origem))
		p.Sha256 = origem
		if _, err := db.New(tx).CriarArquivo(ctx, p); err != nil {
			t.Errorf("origem %s recusada: %v", origem, err)
		}
	}
}

func TestMesmoConteudoMesmoDocumentoQualquerOrigem(t *testing.T) {
	q, a, _ := preparar(t)
	ctx := t.Context()
	colado := db.CriarArquivoParams{TenantID: a.tenant, ContatoID: a.contato, Tipo: "processo", Origem: texto("texto"),
		Titulo: texto("Petição"), NomeArquivo: "peticao.txt", Mime: "text/plain; charset=utf-8", Tamanho: 1, Sha256: "c",
		CriadoPor: a.usuario}
	baixado := colado
	baixado.Origem, baixado.Titulo, baixado.Url = texto("link"), texto("Outro"), texto("https://x.com/p")
	um, err1 := q.CriarArquivo(ctx, colado)
	dois, err2 := q.CriarArquivo(ctx, colado)
	tres, err3 := q.CriarArquivo(ctx, baixado)
	if err := errors.Join(err1, err2, err3); err != nil {
		t.Fatal(err)
	}
	if um.ID != dois.ID || um.ID != tres.ID {
		t.Fatalf("mesmo sha no contato devolve o mesmo documento: %v %v %v", um.ID, dois.ID, tres.ID)
	}
	if tres.Origem.String != "texto" || tres.Titulo.String != "Petição" || tres.Url.Valid {
		t.Errorf("a repetida fica como nasceu: %+v", tres)
	}
}

func TestTenantNaoListaDocumentoColadoDeOutro(t *testing.T) {
	q, a, b := preparar(t)
	ctx := t.Context()
	_, err := q.CriarArquivo(ctx, db.CriarArquivoParams{TenantID: a.tenant, ContatoID: a.contato, Tipo: "processo",
		Origem: texto("link"), Titulo: texto("Acórdão"), Url: texto("https://x.com/a"), NomeArquivo: "a.txt",
		Mime: "text/plain; charset=utf-8", Tamanho: 1, Sha256: "l", CriadoPor: a.usuario})
	if err != nil {
		t.Fatal(err)
	}
	docs, err := q.ListarDocumentosContato(ctx, db.ListarDocumentosContatoParams{TenantID: a.tenant, ContatoID: a.contato})
	if err != nil || len(docs) != 1 || docs[0].Origem.String != "link" || docs[0].Titulo.String != "Acórdão" ||
		docs[0].Url.String != "https://x.com/a" {
		t.Fatalf("A lista o próprio com origem, título e url: %+v %v", docs, err)
	}
	alheios, err := q.ListarDocumentosContato(ctx, db.ListarDocumentosContatoParams{TenantID: b.tenant, ContatoID: a.contato})
	if err != nil || len(alheios) != 0 {
		t.Errorf("tenant B listou documento de A: %+v %v", alheios, err)
	}
}
