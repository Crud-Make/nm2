package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

func outroUsuario(t *testing.T, tx pgx.Tx, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := tx.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'u', 'atendente', 'h') RETURNING id`, tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func novoPerfil(t *testing.T, q *db.Queries, tenant, dono pgtype.UUID, nome string) db.CriarPerfilEscritaRow {
	t.Helper()
	p, err := q.CriarPerfilEscrita(t.Context(), db.CriarPerfilEscritaParams{TenantID: tenant, DonoID: dono, Nome: nome,
		Campos: []byte(`{"tom":"firme","formalidade":"formal","extensao":"media"}`), ChaveIdempotencia: novaChave()})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func novaPecaEstilo(t *testing.T, q *db.Queries, tenant, dono pgtype.UUID, sha string) db.ArquivoMinuta {
	t.Helper()
	a, err := q.CriarPecaEstilo(t.Context(), db.CriarPecaEstiloParams{TenantID: tenant, NomeArquivo: "e.docx", Mime: "x",
		Tamanho: 1, Sha256: sha, CriadoPor: dono})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestPerfilSoDoDono(t *testing.T) {
	tx, a, b := prepararTx(t)
	q, ctx := db.New(tx), t.Context()
	colega := outroUsuario(t, tx, a.tenant)
	p := novoPerfil(t, q, a.tenant, a.usuario, "Contestação")
	for _, quem := range []struct {
		nome         string
		tenant, dono pgtype.UUID
	}{{"outro dono", a.tenant, colega}, {"outro tenant", b.tenant, b.usuario}} {
		if _, err := q.AcharPerfilEscrita(ctx, db.AcharPerfilEscritaParams{TenantID: quem.tenant, ID: p.ID, DonoID: quem.dono}); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s achou o perfil: %v", quem.nome, err)
		}
		if l, err := q.ListarPerfisEscrita(ctx, db.ListarPerfisEscritaParams{TenantID: quem.tenant, DonoID: quem.dono}); err != nil || len(l) != 0 {
			t.Errorf("%s listou o perfil: %v %v", quem.nome, l, err)
		}
		if _, err := q.EditarPerfilEscrita(ctx, db.EditarPerfilEscritaParams{TenantID: quem.tenant, ID: p.ID, DonoID: quem.dono,
			Nome: "x", Campos: []byte(`{}`)}); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s editou o perfil: %v", quem.nome, err)
		}
		if n, err := q.ApagarPerfilEscrita(ctx, db.ApagarPerfilEscritaParams{TenantID: quem.tenant, ID: p.ID, DonoID: quem.dono}); err != nil || n != 0 {
			t.Errorf("%s apagou o perfil: %d %v", quem.nome, n, err)
		}
	}
	if l, err := q.NomesPerfis(ctx, db.NomesPerfisParams{TenantID: b.tenant, Ids: []pgtype.UUID{p.ID}}); err != nil || len(l) != 0 {
		t.Errorf("tenant B leu o nome do perfil: %v %v", l, err)
	}
	if got, err := q.AcharPerfilEscrita(ctx, db.AcharPerfilEscritaParams{TenantID: a.tenant, ID: p.ID, DonoID: a.usuario}); err != nil || got.Nome != "Contestação" {
		t.Fatalf("o dono não achou o próprio perfil intacto: %v %v", got.Nome, err)
	}
}

func TestPerfilPecasSoDeEstiloDoDono(t *testing.T) {
	tx, a, b := prepararTx(t)
	q, ctx := db.New(tx), t.Context()
	colega := outroUsuario(t, tx, a.tenant)
	p := novoPerfil(t, q, a.tenant, a.usuario, "Recurso")
	minha1, minha2 := novaPecaEstilo(t, q, a.tenant, a.usuario, "m1"), novaPecaEstilo(t, q, a.tenant, a.usuario, "m2")
	doColega := novaPecaEstilo(t, q, a.tenant, colega, "c1")
	deB := novaPecaEstilo(t, q, b.tenant, b.usuario, "b1")

	inserir := func(ids ...pgtype.UUID) int64 {
		n, err := q.InserirPecasPerfil(ctx, db.InserirPecasPerfilParams{TenantID: a.tenant, PerfilID: p.ID, ArquivoIds: ids, DonoID: a.usuario})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := inserir(doColega.ID, deB.ID); n != 0 {
		t.Errorf("entraram peças de outro dono ou tenant: %d", n)
	}
	if n := inserir(minha2.ID, minha1.ID); n != 2 {
		t.Fatalf("as duas peças do dono deviam entrar: %d", n)
	}
	l, err := q.ListarPecasDePerfis(ctx, db.ListarPecasDePerfisParams{TenantID: a.tenant, PerfilIds: []pgtype.UUID{p.ID}})
	if err != nil || len(l) != 2 || l[0].ArquivoID != minha2.ID || l[1].ArquivoID != minha1.ID {
		t.Fatalf("a ordem dada devia ficar guardada: %v %v", l, err)
	}
	if l, err := q.ListarPecasDePerfis(ctx, db.ListarPecasDePerfisParams{TenantID: b.tenant, PerfilIds: []pgtype.UUID{p.ID}}); err != nil || len(l) != 0 {
		t.Errorf("tenant B listou as peças: %v %v", l, err)
	}
	if l, err := q.ListarPecasEstiloPorIds(ctx, db.ListarPecasEstiloPorIdsParams{TenantID: a.tenant, CriadoPor: a.usuario,
		Ids: []pgtype.UUID{minha1.ID, doColega.ID, deB.ID}}); err != nil || len(l) != 1 || l[0].ID != minha1.ID || l[0].Estado != "extraindo" {
		t.Errorf("conferir devia achar só a peça do dono, com o estado: %v %v", l, err)
	}
}

func TestPerfilTextosTrocaEApagarPeca(t *testing.T) {
	q, a, b := preparar(t)
	ctx := t.Context()
	p := novoPerfil(t, q, a.tenant, a.usuario, "Recurso")
	minha1, minha2 := novaPecaEstilo(t, q, a.tenant, a.usuario, "m1"), novaPecaEstilo(t, q, a.tenant, a.usuario, "m2")
	inserir := func(ids ...pgtype.UUID) int64 {
		n, err := q.InserirPecasPerfil(ctx, db.InserirPecasPerfilParams{TenantID: a.tenant, PerfilID: p.ID, ArquivoIds: ids, DonoID: a.usuario})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := inserir(minha1.ID, minha2.ID); n != 2 {
		t.Fatalf("as duas peças do dono deviam entrar: %d", n)
	}

	// Só a peça pronta vai para a geração.
	if _, err := q.MarcarExtracao(ctx, db.MarcarExtracaoParams{TenantID: a.tenant, ID: minha1.ID, Estado: "pronto", Texto: "Excelência"}); err != nil {
		t.Fatal(err)
	}
	if txt, err := q.ListarTextosPecasPerfil(ctx, db.ListarTextosPecasPerfilParams{TenantID: a.tenant, PerfilID: p.ID}); err != nil || len(txt) != 1 || txt[0] != "Excelência" {
		t.Errorf("só o texto da peça pronta: %v %v", txt, err)
	}
	if txt, err := q.ListarTextosPecasPerfil(ctx, db.ListarTextosPecasPerfilParams{TenantID: b.tenant, PerfilID: p.ID}); err != nil || len(txt) != 0 {
		t.Errorf("tenant B leu os textos: %v %v", txt, err)
	}

	// Trocar: apagar e inserir de novo na mesma transação.
	if err := q.ApagarPecasPerfil(ctx, db.ApagarPecasPerfilParams{TenantID: a.tenant, PerfilID: p.ID}); err != nil {
		t.Fatal(err)
	}
	if n := inserir(minha1.ID); n != 1 {
		t.Fatalf("trocar as peças: %d", n)
	}

	// Apagar a peça de estilo a tira do perfil.
	if _, err := q.ApagarEstilo(ctx, db.ApagarEstiloParams{TenantID: a.tenant, ID: minha1.ID, CriadoPor: a.usuario}); err != nil {
		t.Fatal(err)
	}
	if l, err := q.ListarPecasDePerfis(ctx, db.ListarPecasDePerfisParams{TenantID: a.tenant, PerfilIds: []pgtype.UUID{p.ID}}); err != nil || len(l) != 0 {
		t.Errorf("a peça apagada ficou no perfil: %v %v", l, err)
	}
}

func TestPerfilNomeEChave(t *testing.T) {
	tx, a, _ := prepararTx(t)
	q, ctx := db.New(tx), t.Context()
	colega := outroUsuario(t, tx, a.tenant)
	novoPerfil(t, q, a.tenant, a.usuario, "Inicial")

	if code := violacao(t, tx, func(q *db.Queries) error {
		_, err := q.CriarPerfilEscrita(ctx, db.CriarPerfilEscritaParams{TenantID: a.tenant, DonoID: a.usuario, Nome: "Inicial",
			Campos: []byte(`{}`), ChaveIdempotencia: novaChave()})
		return err
	}); code != "23505" {
		t.Errorf("nome repetido do mesmo dono devia dar 23505: %q", code)
	}
	novoPerfil(t, q, a.tenant, colega, "Inicial") // o mesmo nome de outro dono passa

	params := db.CriarPerfilEscritaParams{TenantID: a.tenant, DonoID: a.usuario, Nome: "Apelação", Campos: []byte(`{}`),
		ChaveIdempotencia: novaChave()}
	um, err1 := q.CriarPerfilEscrita(ctx, params)
	params.Nome = "Outro nome"
	repetido, err2 := q.CriarPerfilEscrita(ctx, params)
	if err1 != nil || err2 != nil || !um.Criado || repetido.Criado || repetido.ID != um.ID || repetido.Nome != "Apelação" {
		t.Fatalf("a mesma chave devia devolver o mesmo perfil: %v %v %+v %+v", err1, err2, um, repetido)
	}
	if l, err := q.ListarPerfisEscrita(ctx, db.ListarPerfisEscritaParams{TenantID: a.tenant, DonoID: a.usuario}); err != nil || len(l) != 2 {
		t.Errorf("a chave repetida duplicou: %v %v", l, err)
	}
}

func TestApagarPerfilZeraMinuta(t *testing.T) {
	q, a, b := preparar(t)
	ctx := t.Context()
	p := novoPerfil(t, q, a.tenant, a.usuario, "Contestação")
	chave := novaChave()
	m, err := q.CriarMinuta(ctx, db.CriarMinutaParams{
		Esforco: "equilibrado", Tamanho: "longo", Planejamento: "instantanea", Modo: "minuta", Aderencia: "rigoroso", PerfilID: p.ID,
		TenantID: a.tenant, ContatoID: a.contato, Titulo: "Inicial", DocumentoIds: []pgtype.UUID{},
		ChaveIdempotencia: chave, CriadaPor: a.usuario,
	})
	if err != nil || m.PerfilID != p.ID {
		t.Fatalf("a minuta devia nascer com o perfil: %v %v", m.PerfilID, err)
	}
	if n, err := q.GravarInsumosMinuta(ctx, db.GravarInsumosMinutaParams{TenantID: a.tenant, ID: m.ID,
		Estilo: pgtype.Text{String: "perfil", Valid: true}, HabilidadeIds: []pgtype.UUID{}}); err != nil || n != 1 {
		t.Fatalf("estilo perfil devia ser aceito: %d %v", n, err)
	}
	if n, err := q.ApagarPerfilEscrita(ctx, db.ApagarPerfilEscritaParams{TenantID: a.tenant, ID: p.ID, DonoID: a.usuario}); err != nil || n != 1 {
		t.Fatalf("o dono devia apagar o perfil: %d %v", n, err)
	}
	depois, err := q.AcharMinuta(ctx, db.AcharMinutaParams{TenantID: a.tenant, ID: m.ID})
	if err != nil || depois.PerfilID.Valid {
		t.Fatalf("a minuta devia ficar sem perfil: %v %v", depois.PerfilID, err)
	}
	if achada, err := q.AcharMinutaPorChave(ctx, db.AcharMinutaPorChaveParams{TenantID: a.tenant, ChaveIdempotencia: chave}); err != nil || achada.ID != m.ID {
		t.Errorf("a mesma chave devia achar a minuta: %v %v", achada.ID, err)
	}
	if _, err := q.AcharMinutaPorChave(ctx, db.AcharMinutaPorChaveParams{TenantID: b.tenant, ChaveIdempotencia: chave}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B achou a minuta pela chave: %v", err)
	}
}
