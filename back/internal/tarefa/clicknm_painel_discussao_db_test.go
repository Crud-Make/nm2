package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-I2 contra o Postgres: as queries da discussão do painel (0148). Tenant, autor, cursor e idempotência.

func comentarNoPainel(t *testing.T, q *db.Queries, e escritorio, painel pgtype.UUID, texto string, chave pgtype.UUID) (db.CriarComentarioPainelRow, error) {
	t.Helper()
	return q.CriarComentarioPainel(t.Context(), db.CriarComentarioPainelParams{TenantID: e.tenant, VisualizacaoID: painel,
		UsuarioID: e.usuario, Texto: texto, Mencionados: []pgtype.UUID{}, ChaveIdempotencia: chave})
}

func comentariosDoPainel(t *testing.T, q *db.Queries, e escritorio, painel, antesDe pgtype.UUID) []db.ComentariosDoPainelRow {
	t.Helper()
	cs, err := q.ComentariosDoPainel(t.Context(), db.ComentariosDoPainelParams{TenantID: e.tenant, VisualizacaoID: painel,
		UsuarioID: e.usuario, AntesDe: antesDe})
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

func TestDiscussaoPainelTenantANaoLeEditaNemApagaB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	painelB := novaVisualizacao(t, q, b, "Painel", db.CriarVisualizacaoParams{Tipo: "painel"})
	doB, err := comentarNoPainel(t, q, b, painelB.ID, "Do B", pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}

	if cs := comentariosDoPainel(t, q, a, painelB.ID, pgtype.UUID{}); len(cs) != 0 {
		t.Fatalf("A leu os comentários de B: %+v", cs)
	}
	if _, err := comentarNoPainel(t, q, a, painelB.ID, "Invadido", pgtype.UUID{}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A comentou no painel de B: %v", err)
	}
	// Mesmo sabendo o autor de B, o tenant da sessão de A não acha a linha.
	if _, err := q.EditarComentarioPainel(ctx, db.EditarComentarioPainelParams{TenantID: a.tenant, ID: doB.ID,
		AutorID: b.usuario, Texto: "Invadido"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A editou o comentário de B: %v", err)
	}
	if n, err := q.ApagarComentarioPainel(ctx, db.ApagarComentarioPainelParams{TenantID: a.tenant, ID: doB.ID,
		AutorID: b.usuario}); err != nil || n != 0 {
		t.Fatalf("A apagou o comentário de B: %d %v", n, err)
	}
	if cs := comentariosDoPainel(t, q, b, painelB.ID, pgtype.UUID{}); len(cs) != 1 || cs[0].Texto != "Do B" || cs[0].EditadoEm.Valid {
		t.Fatalf("o comentário de B mudou: %+v", cs)
	}
}

func TestDiscussaoPainelSoOAutorEditaEApaga(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	bia := atendenteNovo(t, pool, e)
	painel := novaVisualizacao(t, q, e, "Painel", db.CriarVisualizacaoParams{Tipo: "painel"})
	c, err := comentarNoPainel(t, q, e, painel.ID, "Primeiro", pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	if c.AutorNome.String != "Dra. Ana" {
		t.Fatalf("autor = %+v", c.AutorNome)
	}

	if _, err := q.EditarComentarioPainel(ctx, db.EditarComentarioPainelParams{TenantID: e.tenant, ID: c.ID,
		AutorID: bia.UsuarioID, Texto: "Da Bia"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("outra pessoa editou: %v", err)
	}
	if n, _ := q.ApagarComentarioPainel(ctx, db.ApagarComentarioPainelParams{TenantID: e.tenant, ID: c.ID,
		AutorID: bia.UsuarioID}); n != 0 {
		t.Fatal("outra pessoa apagou")
	}
	ed, err := q.EditarComentarioPainel(ctx, db.EditarComentarioPainelParams{TenantID: e.tenant, ID: c.ID,
		AutorID: e.usuario, Texto: "Corrigido"})
	if err != nil || ed.Texto != "Corrigido" || !ed.EditadoEm.Valid {
		t.Fatalf("o autor não editou: %+v %v", ed, err)
	}
	if n, err := q.ApagarComentarioPainel(ctx, db.ApagarComentarioPainelParams{TenantID: e.tenant, ID: c.ID,
		AutorID: e.usuario}); err != nil || n != 1 {
		t.Fatalf("o autor não apagou: %d %v", n, err)
	}
}

func TestDiscussaoPainelCursorEIdempotencia(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	painel := novaVisualizacao(t, q, e, "Painel", db.CriarVisualizacaoParams{Tipo: "painel"})
	chave := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	primeiro, err := comentarNoPainel(t, q, e, painel.ID, "Com chave", chave)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := comentarNoPainel(t, q, e, painel.ID, "Com chave", chave); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a mesma chave criou de novo: %v", err)
	}
	ja, err := q.ComentarioPainelPorChave(ctx, db.ComentarioPainelPorChaveParams{TenantID: e.tenant,
		VisualizacaoID: painel.ID, ChaveIdempotencia: chave})
	if err != nil || ja.ID != primeiro.ID {
		t.Fatalf("pela chave = %+v %v", ja, err)
	}
	// 54 no total, todos no mesmo instante (mesma transação): o desempate é o id.
	if _, err := pool.Exec(ctx, `INSERT INTO visualizacoes_comentarios (tenant_id, visualizacao_id, autor_id, texto)
		SELECT $1, $2, $3, 'n' || g FROM generate_series(1, 53) g`, e.tenant, painel.ID, e.usuario); err != nil {
		t.Fatal(err)
	}

	p1 := comentariosDoPainel(t, q, e, painel.ID, pgtype.UUID{})
	p2 := comentariosDoPainel(t, q, e, painel.ID, p1[len(p1)-1].ID)
	if len(p1) != 50 || len(p2) != 4 || p2[len(p2)-1].ID != primeiro.ID {
		t.Fatalf("páginas = %d e %d", len(p1), len(p2))
	}
	vistos := map[pgtype.UUID]bool{}
	for _, c := range append(p1, p2...) {
		if vistos[c.ID] {
			t.Fatalf("repetiu %v", c.ID)
		}
		vistos[c.ID] = true
	}
}

func TestDiscussaoPainelPrivadoDeOutraPessoa(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	bia := atendenteNovo(t, pool, e)
	privado := novaVisualizacao(t, q, e, "Meu painel", db.CriarVisualizacaoParams{Tipo: "painel", Privada: true})
	if _, err := comentarNoPainel(t, q, e, privado.ID, "Só eu vejo", pgtype.UUID{}); err != nil {
		t.Fatal(err)
	}
	daBia := escritorio{tenant: e.tenant, usuario: bia.UsuarioID}
	if cs := comentariosDoPainel(t, q, daBia, privado.ID, pgtype.UUID{}); len(cs) != 0 {
		t.Fatalf("Bia leu o painel privado: %+v", cs)
	}
	if _, err := comentarNoPainel(t, q, daBia, privado.ID, "Oi", pgtype.UUID{}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("Bia comentou no painel privado: %v", err)
	}
	lista := novaVisualizacao(t, q, e, "Lista", db.CriarVisualizacaoParams{})
	if _, err := comentarNoPainel(t, q, e, lista.ID, "Na lista", pgtype.UUID{}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("comentou numa visualização que não é painel: %v", err)
	}
}
