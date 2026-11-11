package painel

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/painel/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Cenários 14 a 17 da spec 049-C e o isolamento de tenant, contra o Postgres.

func novoUsuario(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, ativo bool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash, ativo)
		VALUES ($1, 'u' || uuidv7() || '@teste.br', 'Dra. Ana', 'admin', 'x', $2) RETURNING id`, tenant, ativo).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func novoTenant(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestLembretesBanco(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	euA, colegaA, inativoA := novoUsuario(t, pool, a, true), novoUsuario(t, pool, a, true), novoUsuario(t, pool, a, false)
	euB := novoUsuario(t, pool, b, true)
	chave := pgtype.Text{String: "k1", Valid: true}

	criar := func(tenant, para, por pgtype.UUID, k pgtype.Text) (db.CriarLembreteRow, error) {
		return q.CriarLembrete(ctx, db.CriarLembreteParams{TenantID: tenant, ParaUsuarioID: para, CriadoPor: por,
			Mensagem: "Ligar para o cliente", ChaveIdempotencia: k})
	}

	l1, err := criar(a, euA, colegaA, chave)
	if err != nil || !l1.Criado || l1.Status != "pendente" {
		t.Fatalf("criar: %+v %v", l1, err)
	}
	if rep, err := criar(a, euA, colegaA, chave); err != nil || rep.Criado || rep.ID != l1.ID {
		t.Fatalf("idempotência: %+v %v", rep, err)
	}
	for nome, para := range map[string]pgtype.UUID{"inativo": inativoA, "outro tenant": euB} {
		if _, err := criar(a, para, colegaA, pgtype.Text{}); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("%s: esperava sem linha, veio %v", nome, err)
		}
	}

	lista, err := q.ListarLembretesPara(ctx, db.ListarLembretesParaParams{TenantID: a, ParaUsuarioID: euA})
	if err != nil || len(lista) != 1 || lista[0].CriadoPorNome != "Dra. Ana" {
		t.Fatalf("listar A: %+v %v", lista, err)
	}
	if lB, err := q.ListarLembretesPara(ctx, db.ListarLembretesParaParams{TenantID: b, ParaUsuarioID: euA}); err != nil || len(lB) != 0 {
		t.Fatalf("tenant B leu o A: %+v %v", lB, err)
	}

}

func TestLembretesMudarStatus(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	euA, colegaA := novoUsuario(t, pool, a, true), novoUsuario(t, pool, a, true)
	l1, err := q.CriarLembrete(ctx, db.CriarLembreteParams{TenantID: a, ParaUsuarioID: euA, CriadoPor: colegaA, Mensagem: "Oi"})
	if err != nil {
		t.Fatal(err)
	}
	mudar := func(tenant, para pgtype.UUID, status string) (db.MudarStatusLembreteRow, error) {
		return q.MudarStatusLembrete(ctx, db.MudarStatusLembreteParams{TenantID: tenant, ID: l1.ID, ParaUsuarioID: para, Status: status})
	}
	if _, err := mudar(a, colegaA, "concluido"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("quem não é destinatário mudou: %v", err)
	}
	if _, err := mudar(b, euA, "concluido"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B mudou o A: %v", err)
	}
	if m, err := mudar(a, euA, "concluido"); err != nil || !m.ConcluidoEm.Valid {
		t.Fatalf("concluir: %+v %v", m, err)
	}
	if m, err := mudar(a, euA, "pendente"); err != nil || m.ConcluidoEm.Valid {
		t.Fatalf("reabrir: %+v %v", m, err)
	}
}
