package audiencia

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Cenários 5, 7, 13 e 32 da spec 033-A contra o Postgres.

type escritorio struct {
	tenant, usuario, cliente pgtype.UUID
}

func novoEscritorio(t *testing.T, pool *pgxpool.Pool) escritorio {
	t.Helper()
	var e escritorio
	ctx := t.Context()
	if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&e.tenant); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'u' || uuidv7() || '@teste.br', 'Dra. Ana', 'admin', 'x') RETURNING id`, e.tenant).Scan(&e.usuario); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente') RETURNING id`, e.tenant).Scan(&e.cliente); err != nil {
		t.Fatal(err)
	}
	return e
}

func criarComBarema(t *testing.T, pool *pgxpool.Pool, e escritorio, chave string) db.CriarAudienciaRow {
	t.Helper()
	ctx := t.Context()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // depois do Commit o rollback não faz nada
	q := db.New(tx)
	a, err := q.CriarAudiencia(ctx, db.CriarAudienciaParams{
		TenantID: e.tenant, ClienteID: e.cliente, Tipo: "conciliacao", CriadoPor: e.usuario,
		DataHora:          pgtype.Timestamptz{Time: time.Now().Add(10 * 24 * time.Hour), Valid: true},
		ChaveIdempotencia: pgtype.Text{String: chave, Valid: chave != ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	if a.Criada {
		if _, err := q.CriarItensBarema(ctx, db.CriarItensBaremaParams{
			TenantID: e.tenant, AudienciaID: a.ID,
			Categorias: []string{"geral", "conciliacao"},
			Rotulos:    []string{"Cliente ciente da audiência", "Proposta levantada"},
			Ordens:     []int32{1, 2},
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestAudiencias_TenantANaoLeB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	criarComBarema(t, pool, a, "")
	doB := criarComBarema(t, pool, b, "")

	lista, err := q.ListarAudiencias(ctx, db.ListarAudienciasParams{TenantID: a.tenant, Limite: 50})
	if err != nil || len(lista) != 1 || lista[0].ID == doB.ID {
		t.Fatalf("tenant A listou %+v, %v", lista, err)
	}
	if _, err := q.VerAudiencia(ctx, db.VerAudienciaParams{TenantID: a.tenant, ID: doB.ID}); err == nil {
		t.Fatal("tenant A abriu a audiência do B")
	}
	if b, err := q.ListarBarema(ctx, db.ListarBaremaParams{TenantID: a.tenant, AudienciaID: doB.ID}); err != nil || len(b) != 0 {
		t.Fatalf("tenant A leu o barema do B: %d, %v", len(b), err)
	}
	if _, err := q.EditarAudiencia(ctx, db.EditarAudienciaParams{TenantID: a.tenant, ID: doB.ID, MudarStatus: true, Status: "cancelada"}); err == nil {
		t.Fatal("tenant A editou a audiência do B")
	}
	if _, err := q.AdicionarItemBarema(ctx, db.AdicionarItemBaremaParams{TenantID: a.tenant, AudienciaID: doB.ID, Rotulo: "x"}); err == nil {
		t.Fatal("tenant A pôs item no barema do B")
	}
	itensB, err := q.ListarBarema(ctx, db.ListarBaremaParams{TenantID: b.tenant, AudienciaID: doB.ID})
	if err != nil || len(itensB) != 2 {
		t.Fatalf("barema do B: %d, %v", len(itensB), err)
	}
	if _, err := q.MarcarItemBarema(ctx, db.MarcarItemBaremaParams{TenantID: a.tenant, ID: itensB[0].ID, Status: "concluido", ResponsavelID: a.usuario}); err == nil {
		t.Fatal("tenant A marcou item do B")
	}
	if _, err := q.RemoverItemBarema(ctx, db.RemoverItemBaremaParams{TenantID: a.tenant, ID: itensB[0].ID}); err == nil {
		t.Fatal("tenant A removeu item do B")
	}
	linhas, err := q.LinhasDoResumo(ctx, db.LinhasDoResumoParams{TenantID: a.tenant, Desde: pgtype.Timestamptz{Time: time.Now(), Valid: true}})
	if err != nil || len(linhas) != 1 {
		t.Fatalf("resumo do A: %d, %v", len(linhas), err)
	}
}

func TestAudiencias_RepetirChaveDevolveAMesma(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	primeira := criarComBarema(t, pool, e, "chave-1")
	repetida := criarComBarema(t, pool, e, "chave-1")
	if !primeira.Criada || repetida.Criada || repetida.ID != primeira.ID {
		t.Fatalf("idempotência: %+v %+v", primeira, repetida)
	}
	itens, err := q.ListarBarema(ctx, db.ListarBaremaParams{TenantID: e.tenant, AudienciaID: primeira.ID})
	if err != nil || len(itens) != 2 {
		t.Fatalf("barema duplicou: %d, %v", len(itens), err)
	}
}

func TestAudiencias_MarcarEAdicionarItem(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	primeira := criarComBarema(t, pool, e, "")
	itens, err := q.ListarBarema(ctx, db.ListarBaremaParams{TenantID: e.tenant, AudienciaID: primeira.ID})
	if err != nil {
		t.Fatal(err)
	}

	novo, err := q.AdicionarItemBarema(ctx, db.AdicionarItemBaremaParams{TenantID: e.tenant, AudienciaID: primeira.ID, Rotulo: "Extra"})
	if err != nil || novo.Ordem != 2 || novo.Categoria != "geral" {
		t.Fatalf("item novo: %+v, %v", novo, err)
	}

	marcar := db.MarcarItemBaremaParams{TenantID: e.tenant, ID: itens[0].ID, Status: "concluido", ResponsavelID: e.usuario}
	if _, err := q.MarcarItemBarema(ctx, marcar); err != nil {
		t.Fatal(err)
	}
	if _, err := q.MarcarItemBarema(ctx, marcar); err == nil {
		t.Fatal("marcar de novo devia não mudar nada")
	}
	v, err := q.VerAudiencia(ctx, db.VerAudienciaParams{TenantID: e.tenant, ID: primeira.ID})
	if err != nil || v.TotalItens != 3 || v.ItensFeitos != 1 || v.ClienteCientePendente {
		t.Fatalf("contagens: %+v, %v", v, err)
	}
	if _, err := q.MarcarItemBarema(ctx, db.MarcarItemBaremaParams{TenantID: e.tenant, ID: itens[0].ID, Status: "pendente"}); err != nil {
		t.Fatal(err)
	}
	item, err := q.VerItemBarema(ctx, db.VerItemBaremaParams{TenantID: e.tenant, ID: itens[0].ID})
	if err != nil || item.ResponsavelID.Valid || item.ConcluidoEm.Valid {
		t.Fatalf("desmarcar não limpou: %+v, %v", item, err)
	}
}
