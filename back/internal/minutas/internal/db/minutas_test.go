package db_test

import (
	"errors"
	"math/big"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

type escritorio struct {
	tenant, usuario, contato pgtype.UUID
}

func preparar(t *testing.T) (*db.Queries, escritorio, escritorio) {
	t.Helper()
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	return db.New(tx), novoEscritorio(t, tx), novoEscritorio(t, tx)
}

func novoEscritorio(t *testing.T, tx pgx.Tx) escritorio {
	t.Helper()
	var e escritorio
	err := tx.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('minutas') RETURNING id),
		us AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@x.com', 'u', 'admin', 'h' FROM tn RETURNING tenant_id, id),
		ct AS (INSERT INTO contatos (tenant_id, canal, id_externo) SELECT id, 'whatsapp', uuidv7()::text FROM tn
			RETURNING id)
		SELECT us.tenant_id, us.id, ct.id FROM us, ct`).Scan(&e.tenant, &e.usuario, &e.contato)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func novaMinuta(t *testing.T, q *db.Queries, e escritorio, chave pgtype.UUID) db.CriarMinutaRow {
	t.Helper()
	m, err := q.CriarMinuta(t.Context(), db.CriarMinutaParams{
		Esforco: "equilibrado", Tamanho: "longo", Planejamento: "instantanea", Modo: "minuta", Aderencia: "rigoroso",
		TenantID: e.tenant, ContatoID: e.contato, Titulo: "Inicial", DocumentoIds: []pgtype.UUID{},
		ChaveIdempotencia: chave, CriadaPor: e.usuario,
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func uuid(b byte) pgtype.UUID { return pgtype.UUID{Bytes: [16]byte{15: b}, Valid: true} }

func TestTenantNaoLeOutro(t *testing.T) {
	q, a, b := preparar(t)
	ctx := t.Context()
	arq, err := q.CriarArquivo(ctx, db.CriarArquivoParams{TenantID: a.tenant, ContatoID: a.contato, Tipo: "processo",
		Origem: origemPDF, NomeArquivo: "p.pdf", Mime: "application/pdf", Tamanho: 1, Sha256: "s", CriadoPor: a.usuario})
	if err != nil {
		t.Fatal(err)
	}
	m := novaMinuta(t, q, a, uuid(1))

	if _, err := q.AcharArquivo(ctx, db.AcharArquivoParams{TenantID: b.tenant, ID: arq.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B achou arquivo de A: %v", err)
	}
	if _, err := q.AcharMinuta(ctx, db.AcharMinutaParams{TenantID: b.tenant, ID: m.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B achou minuta de A: %v", err)
	}
	docs, err := q.ListarDocumentosContato(ctx, db.ListarDocumentosContatoParams{TenantID: b.tenant, ContatoID: a.contato})
	if err != nil || len(docs) != 0 {
		t.Errorf("tenant B listou documentos de A: %v %v", docs, err)
	}
	lista, err := q.ListarMinutas(ctx, db.ListarMinutasParams{TenantID: b.tenant, Limite: 10})
	if err != nil || len(lista) != 0 {
		t.Errorf("tenant B listou minutas de A: %v %v", lista, err)
	}
	if n, err := q.DescartarMinuta(ctx, db.DescartarMinutaParams{TenantID: b.tenant, ID: m.ID}); err != nil || n != 0 {
		t.Errorf("tenant B descartou minuta de A: %d %v", n, err)
	}
}

func TestIdempotencia(t *testing.T) {
	q, a, _ := preparar(t)
	ctx := t.Context()
	p := db.CriarArquivoParams{TenantID: a.tenant, Tipo: "modelo", NomeArquivo: "m.docx", Mime: "x", Tamanho: 1,
		Sha256: "s", CriadoPor: a.usuario}
	um, err1 := q.CriarArquivo(ctx, p)
	dois, err2 := q.CriarArquivo(ctx, p)
	if err1 != nil || err2 != nil || um.ID != dois.ID {
		t.Fatalf("mesmo sha devolve o mesmo arquivo: %v %v %v %v", um.ID, dois.ID, err1, err2)
	}
	m1, m2 := novaMinuta(t, q, a, uuid(2)), novaMinuta(t, q, a, uuid(2))
	if !m1.Criada || m2.Criada || m1.ID != m2.ID {
		t.Fatalf("mesma chave devolve a mesma minuta: %+v %+v", m1, m2)
	}
	t1, _ := q.TrocarTimbrado(ctx, db.TrocarTimbradoParams{TenantID: a.tenant, NomeArquivo: "a", Mime: "x", Sha256: "1",
		CriadoPor: a.usuario})
	t2, err := q.TrocarTimbrado(ctx, db.TrocarTimbradoParams{TenantID: a.tenant, NomeArquivo: "b", Mime: "x", Sha256: "2",
		CriadoPor: a.usuario})
	if err != nil || t1.ID != t2.ID || t2.NomeArquivo != "b" {
		t.Fatalf("um timbrado por tenant: %+v %v", t2, err)
	}
}

func TestConflitoDeVersao(t *testing.T) {
	custo := pgtype.Numeric{Int: big.NewInt(125), Exp: -2, Valid: true}
	q, a, _ := preparar(t)
	ctx := t.Context()
	m := novaMinuta(t, q, a, uuid(3))
	if _, err := q.AvancarVersao(ctx, db.AvancarVersaoParams{TenantID: a.tenant, ID: m.ID, VersaoBase: 0}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("minuta gerando não aceita versão: %v", err)
	}
	if v, err := q.ConcluirMinuta(ctx, db.ConcluirMinutaParams{TenantID: a.tenant, ID: m.ID, CustoCentavos: custo}); err != nil || v != 1 {
		t.Fatalf("concluir abre a versão 1: %d %v", v, err)
	}
	if _, err := q.ConcluirMinuta(ctx, db.ConcluirMinutaParams{TenantID: a.tenant, ID: m.ID, CustoCentavos: custo}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("job repetido não conclui de novo: %v", err)
	}
	v, err := q.AvancarVersao(ctx, db.AvancarVersaoParams{TenantID: a.tenant, ID: m.ID, VersaoBase: 1})
	if err != nil || v != 2 {
		t.Fatalf("salvar sobre a 1 vira 2: %d %v", v, err)
	}
	if _, err := q.AvancarVersao(ctx, db.AvancarVersaoParams{TenantID: a.tenant, ID: m.ID, VersaoBase: 1}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("segundo salvar sobre a 1 é conflito: %v", err)
	}
	if _, err := q.InserirVersao(ctx, db.InserirVersaoParams{TenantID: a.tenant, MinutaID: m.ID, Numero: 2,
		Conteudo: []byte(`{"type":"doc"}`)}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.AcharVersao(ctx, db.AcharVersaoParams{TenantID: a.tenant, MinutaID: m.ID, Numero: 2}); err != nil {
		t.Fatalf("achar versão 2: %v", err)
	}
}
