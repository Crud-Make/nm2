package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-I contra o Postgres: o tipo painel, o resumo de IA (cache, limite de 5 min, tenant e privado) e o
// cascade da 0143.

func gravarResumo(t *testing.T, q *db.Queries, e escritorio, painel pgtype.UUID, texto string) error {
	t.Helper()
	_, err := q.GravarResumoPainel(t.Context(), db.GravarResumoPainelParams{TenantID: e.tenant, VisualizacaoID: painel,
		UsuarioID: e.usuario, Texto: texto})
	return err
}

func lerResumo(t *testing.T, q *db.Queries, e escritorio, painel pgtype.UUID) (db.LerResumoPainelRow, error) {
	t.Helper()
	return q.LerResumoPainel(t.Context(), db.LerResumoPainelParams{TenantID: e.tenant, VisualizacaoID: painel, UsuarioID: e.usuario})
}

// envelhecer põe o resumo 6 min no passado, para o limite liberar.
func envelhecer(t *testing.T, pool *pgxpool.Pool, painel pgtype.UUID) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `UPDATE paineis_resumos SET gerado_em = now() - interval '6 minutes'
		WHERE visualizacao_id = $1`, painel); err != nil {
		t.Fatal(err)
	}
}

func TestResumoPainelTenantANaoLeNemGravaB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	painelB := novaVisualizacao(t, q, b, "Painel", db.CriarVisualizacaoParams{Tipo: "painel"})
	if err := gravarResumo(t, q, b, painelB.ID, "Resumo do B"); err != nil {
		t.Fatal(err)
	}
	envelhecer(t, pool, painelB.ID)

	if _, err := lerResumo(t, q, a, painelB.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A leu o resumo de B: %v", err)
	}
	if err := gravarResumo(t, q, a, painelB.ID, "Invadido"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A gravou o resumo de B: %v", err)
	}
	if r, err := lerResumo(t, q, b, painelB.ID); err != nil || r.Texto != "Resumo do B" {
		t.Fatalf("o resumo de B mudou: %+v %v", r, err)
	}
}

func TestResumoPainelCacheELimiteDe5Min(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	painel := novaVisualizacao(t, q, e, "Painel", db.CriarVisualizacaoParams{Tipo: "painel"})

	if _, err := lerResumo(t, q, e, painel.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("painel novo não tem resumo: %v", err)
	}
	if err := gravarResumo(t, q, e, painel.ID, "Primeiro"); err != nil {
		t.Fatal(err)
	}
	if err := gravarResumo(t, q, e, painel.ID, "Cedo demais"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("gerar de novo antes de 5 min passou: %v", err)
	}
	r, err := lerResumo(t, q, e, painel.ID)
	if err != nil || r.Texto != "Primeiro" || r.GeradoPor != e.usuario ||
		r.LiberadoEm.Time.Sub(r.GeradoEm.Time).Minutes() != 5 {
		t.Fatalf("o resumo guardado: %+v %v", r, err)
	}
	envelhecer(t, pool, painel.ID)
	if err := gravarResumo(t, q, e, painel.ID, "Segundo"); err != nil {
		t.Fatalf("depois de 5 min substitui: %v", err)
	}
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM paineis_resumos WHERE visualizacao_id = $1`, painel.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("um resumo por painel: %d %v", n, err)
	}
	if r, err := lerResumo(t, q, e, painel.ID); err != nil || r.Texto != "Segundo" {
		t.Fatalf("o novo substitui o antigo: %+v %v", r, err)
	}
}

func TestResumoSoDePainelVisivel(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	lista := novaVisualizacao(t, q, e, "Lista", db.CriarVisualizacaoParams{})
	if err := gravarResumo(t, q, e, lista.ID, "Não é painel"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("lista ganhou resumo: %v", err)
	}
	privado := novaVisualizacao(t, q, e, "Meu painel", db.CriarVisualizacaoParams{Tipo: "painel", Privada: true})
	if err := gravarResumo(t, q, e, privado.ID, "Meu"); err != nil {
		t.Fatal(err)
	}
	envelhecer(t, pool, privado.ID)
	outro := escritorio{tenant: e.tenant, usuario: outroUsuario(t, pool, e.tenant)}
	if _, err := lerResumo(t, q, outro, privado.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("outra pessoa leu o resumo do painel privado: %v", err)
	}
	if err := gravarResumo(t, q, outro, privado.ID, "Dele"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("outra pessoa gravou no painel privado: %v", err)
	}
}

func TestResumoPainelChecksECascade(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	painel := novaVisualizacao(t, q, e, "Painel", db.CriarVisualizacaoParams{Tipo: "painel"})
	if err := gravarResumo(t, q, e, painel.ID, "  "); codigoPg(err) != "23514" {
		t.Fatalf("texto vazio: esperava 23514, veio %v", err)
	}
	if err := gravarResumo(t, q, e, painel.ID, "Resumo"); err != nil {
		t.Fatal(err)
	}
	if n, err := q.ApagarVisualizacao(ctx, db.ApagarVisualizacaoParams{TenantID: e.tenant, ID: painel.ID, UsuarioID: e.usuario}); err != nil || n != 1 {
		t.Fatalf("apagar o painel: %d %v", n, err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM paineis_resumos WHERE tenant_id = $1`, e.tenant).Scan(&n); err != nil || n != 0 {
		t.Fatalf("o resumo ficou depois de apagar o painel: %d %v", n, err)
	}
}
