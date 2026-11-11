package producao

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// Isolamento de tenant, regra de apagar modelo e a versão do documento (spec 034-A) contra o Postgres.

func novoTenant(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func novoUsuario(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, papel string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'Pessoa', $2, 'h') RETURNING id`, tenant, papel).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func novoModelo(t *testing.T, q *db.Queries, tenant, autor pgtype.UUID, nome string) db.ModeloProducao {
	t.Helper()
	m, err := q.CriarModelo(t.Context(), db.CriarModeloParams{
		TenantID: tenant, Tipo: "peticao", Categoria: "Inicial", Nome: nome, Conteudo: "Eu, {{cliente_nome}}", AutorID: autor,
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func gerar(t *testing.T, q *db.Queries, tenant, modelo, autor pgtype.UUID, chave string) db.GerarDocumentoRow {
	t.Helper()
	d, err := q.GerarDocumento(t.Context(), db.GerarDocumentoParams{
		TenantID: tenant, ModeloID: modelo, Conteudo: "Eu, [cliente_nome]", AutorID: autor,
		ChaveIdempotencia: pgtype.Text{String: chave, Valid: chave != ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestProducao_TenantANaoLeModeloDoB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	ua, ub := novoUsuario(t, pool, a, "admin"), novoUsuario(t, pool, b, "admin")
	novoModelo(t, q, a, ua, "Do A")
	doB := novoModelo(t, q, b, ub, "Do B")

	modelos, err := q.ListarModelos(t.Context(), db.ListarModelosParams{TenantID: a, Tipo: "peticao", UsuarioID: ua})
	if err != nil || len(modelos) != 1 || modelos[0].Nome != "Do A" {
		t.Fatalf("tenant A listou %+v, %v", modelos, err)
	}
	if _, err := q.BuscarModelo(t.Context(), db.BuscarModeloParams{TenantID: a, ID: doB.ID}); err == nil {
		t.Fatal("tenant A leu o modelo do B")
	}
	if _, err := q.EditarModelo(t.Context(), db.EditarModeloParams{
		TenantID: a, ID: doB.ID, Tipo: "peticao", Categoria: "x", Nome: "x",
	}); err == nil {
		t.Fatal("tenant A editou o modelo do B")
	}
	if n, err := q.ApagarModelo(t.Context(), db.ApagarModeloParams{TenantID: a, ID: doB.ID, UsuarioID: ua}); err != nil || n != 0 {
		t.Fatalf("tenant A apagou o modelo do B: %d, %v", n, err)
	}
	if err := q.Favoritar(t.Context(), db.FavoritarParams{TenantID: a, ModeloID: doB.ID, UsuarioID: ua}); err == nil {
		t.Fatal("tenant A favoritou o modelo do B")
	}
}

func TestProducao_TenantANaoLeDocumentoDoB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	ua, ub := novoUsuario(t, pool, a, "admin"), novoUsuario(t, pool, b, "admin")
	doB := novoModelo(t, q, b, ub, "Do B")
	docB := gerar(t, q, b, doB.ID, ub, "")

	if _, err := q.GerarDocumento(t.Context(), db.GerarDocumentoParams{TenantID: a, ModeloID: doB.ID, AutorID: ua}); err == nil {
		t.Fatal("tenant A gerou documento do modelo do B")
	}
	docs, err := q.ListarDocumentos(t.Context(), db.ListarDocumentosParams{TenantID: a, Limite: 50})
	if err != nil || len(docs) != 0 {
		t.Fatalf("tenant A listou documentos %+v, %v", docs, err)
	}
	if _, err := q.BuscarDocumento(t.Context(), db.BuscarDocumentoParams{TenantID: a, ID: docB.ID}); err == nil {
		t.Fatal("tenant A leu o documento do B")
	}
	if _, err := q.SalvarDocumento(t.Context(), db.SalvarDocumentoParams{
		TenantID: a, ID: docB.ID, Nome: "x", Status: "rascunho", Versao: docB.Versao,
	}); err == nil {
		t.Fatal("tenant A salvou o documento do B")
	}
	if n, err := q.ApagarDocumento(t.Context(), db.ApagarDocumentoParams{TenantID: a, ID: docB.ID}); err != nil || n != 0 {
		t.Fatalf("tenant A apagou o documento do B: %d, %v", n, err)
	}
}

func TestProducao_FavoritoPrimeiroSemDuplicar(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	tenant := novoTenant(t, pool)
	autor, colega := novoUsuario(t, pool, tenant, "atendente"), novoUsuario(t, pool, tenant, "atendente")
	novoModelo(t, q, tenant, autor, "Alfa")
	beta := novoModelo(t, q, tenant, autor, "Beta")

	for range 2 {
		if err := q.Favoritar(t.Context(), db.FavoritarParams{TenantID: tenant, ModeloID: beta.ID, UsuarioID: colega}); err != nil {
			t.Fatal(err)
		}
	}
	lista, err := q.ListarModelos(t.Context(), db.ListarModelosParams{TenantID: tenant, Tipo: "peticao", UsuarioID: colega})
	if err != nil || len(lista) != 2 || lista[0].Nome != "Beta" || !lista[0].Favorito || lista[1].Favorito {
		t.Fatalf("favorito primeiro e sem duplicar: %+v, %v", lista, err)
	}
}

func TestProducao_DocumentoIdempotenteEVersao(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	tenant := novoTenant(t, pool)
	colega := novoUsuario(t, pool, tenant, "atendente")
	beta := novoModelo(t, q, tenant, colega, "Beta")

	doc := gerar(t, q, tenant, beta.ID, colega, "k1")
	if !doc.Criado || doc.Status != "rascunho" || doc.Versao != 1 || doc.Nome != "Beta" {
		t.Fatalf("documento gerado: %+v", doc)
	}
	if deNovo := gerar(t, q, tenant, beta.ID, colega, "k1"); deNovo.Criado || deNovo.ID != doc.ID {
		t.Fatalf("mesma chave criou outro documento: %+v", deNovo)
	}

	salvo, err := q.SalvarDocumento(t.Context(), db.SalvarDocumentoParams{
		TenantID: tenant, ID: doc.ID, Nome: "Inicial", Conteudo: "texto", Status: "finalizado", Versao: 1,
	})
	if err != nil || salvo.Versao != 2 {
		t.Fatalf("salvar na versão certa: %+v, %v", salvo, err)
	}
	if _, err := q.SalvarDocumento(t.Context(), db.SalvarDocumentoParams{
		TenantID: tenant, ID: doc.ID, Nome: "Inicial", Conteudo: "outro", Status: "finalizado", Versao: 1,
	}); err == nil {
		t.Fatal("versão velha gravou (devia virar 409)")
	}
}

func TestProducao_ApagarModeloSoAutorOuAdmin(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	tenant := novoTenant(t, pool)
	autor, colega, admin := novoUsuario(t, pool, tenant, "atendente"), novoUsuario(t, pool, tenant, "atendente"),
		novoUsuario(t, pool, tenant, "admin")
	beta := novoModelo(t, q, tenant, autor, "Beta")
	doc := gerar(t, q, tenant, beta.ID, colega, "")

	if n, _ := q.ApagarModelo(t.Context(), db.ApagarModeloParams{TenantID: tenant, ID: beta.ID, UsuarioID: colega}); n != 0 {
		t.Fatal("colega que não é autor apagou o modelo")
	}
	if n, err := q.ApagarModelo(t.Context(), db.ApagarModeloParams{TenantID: tenant, ID: beta.ID, UsuarioID: admin}); err != nil || n != 1 {
		t.Fatalf("admin não apagou: %d, %v", n, err)
	}
	ficou, err := q.BuscarDocumento(t.Context(), db.BuscarDocumentoParams{TenantID: tenant, ID: doc.ID})
	if err != nil || ficou.ModeloID.Valid || ficou.TenantID != tenant {
		t.Fatalf("documento devia ficar sem modelo: %+v, %v", ficou, err)
	}
}
