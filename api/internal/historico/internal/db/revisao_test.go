package db

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

func emRevisao(t *testing.T, q *Queries, p ListarRegistrosEmRevisaoParams) []ListarRegistrosEmRevisaoRow {
	t.Helper()
	itens, err := q.ListarRegistrosEmRevisao(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	return itens
}

// Spec 094, Fase 2, item 4: a lista de revisão traz só os sanitizados, a revisar ou revisados, com a última decisão;
// liberar tira o a_revisar; nada cruza de tenant.
func TestRevisaoDosSanitizados(t *testing.T) {
	pool := testebanco.Pool(t)
	q := New(pool)
	a, foto := fotografiaDeTeste(t, pool, novoSha(t, pool))
	b, _ := fotografiaDeTeste(t, pool, novoSha(t, pool))
	if _, err := pool.Exec(t.Context(), `UPDATE permissoes_registros_historicos SET a_revisar = true
		WHERE tenant_id = $1 AND id_externo = 'abc'`, a); err != nil {
		t.Fatal(err)
	}
	usuario := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}

	t.Run("a revisar, sem decisão", func(t *testing.T) { conferirARevisar(t, q, a, foto) })
	t.Run("outro tenant não lista, não grava, não libera", func(t *testing.T) {
		conferirRevisaoDeOutroTenant(t, q, b, foto, usuario)
	})
	t.Run("gravar e liberar", func(t *testing.T) { gravarELiberar(t, q, a, foto, usuario) })
	t.Run("depois de liberar", func(t *testing.T) { conferirDepoisDeLiberar(t, q, a, foto, usuario) })
}

func conferirARevisar(t *testing.T, q *Queries, a, foto pgtype.UUID) {
	t.Helper()
	itens := emRevisao(t, q, ListarRegistrosEmRevisaoParams{TenantID: a, FotografiaID: foto, Situacao: "a_revisar", Limite: 10})
	if len(itens) != 1 || itens[0].IDExterno != "abc" || !itens[0].ARevisar || itens[0].UltimaDecisao != "" ||
		itens[0].UltimaEm.Valid || !strings.Contains(string(itens[0].Dados), `"espaco"`) {
		t.Fatalf("a revisar: %+v", itens)
	}
}

func gravarELiberar(t *testing.T, q *Queries, a, foto, usuario pgtype.UUID) {
	t.Helper()
	revisao := GravarRevisaoParams{TenantID: a, FotografiaID: foto, IDExterno: "abc", Decisao: "liberar",
		Motivo: "conferido", UsuarioID: usuario}
	if n, err := q.GravarRevisao(t.Context(), []GravarRevisaoParams{revisao}); err != nil || n != 1 {
		t.Fatalf("gravar revisão: %d (%v)", n, err)
	}
	if n, err := q.LiberarRevisao(t.Context(), LiberarRevisaoParams{TenantID: a, FotografiaID: foto,
		Ids: []string{"abc", "nao-existe"}, Versao: 1, UsuarioID: usuario}); err != nil || n != 1 {
		t.Fatalf("liberar: %d (%v)", n, err)
	}
}

func conferirDepoisDeLiberar(t *testing.T, q *Queries, a, foto, usuario pgtype.UUID) {
	t.Helper()
	p := ListarRegistrosEmRevisaoParams{TenantID: a, FotografiaID: foto, Situacao: "a_revisar", Limite: 10}
	if itens := emRevisao(t, q, p); len(itens) != 0 {
		t.Fatalf("liberado continuou a revisar: %+v", itens)
	}
	p.Situacao = "revisados"
	itens := emRevisao(t, q, p)
	if len(itens) != 1 || itens[0].ARevisar || itens[0].UltimaDecisao != "liberar" ||
		itens[0].UltimoMotivo != "conferido" || itens[0].UltimoUsuarioID != usuario {
		t.Fatalf("revisados: %+v", itens)
	}
	p.Situacao, p.Depois = "todos", "abc"
	if itens := emRevisao(t, q, p); len(itens) != 0 {
		t.Fatalf("keyset depois de abc: %+v", itens)
	}
}

func conferirRevisaoDeOutroTenant(t *testing.T, q *Queries, b, foto, usuario pgtype.UUID) {
	t.Helper()
	if itens := emRevisao(t, q, ListarRegistrosEmRevisaoParams{TenantID: b, FotografiaID: foto, Situacao: "todos",
		Limite: 10}); len(itens) != 0 {
		t.Fatalf("outro tenant listou a revisão do A: %+v", itens)
	}
	if _, err := q.GravarRevisao(t.Context(), []GravarRevisaoParams{{TenantID: b, FotografiaID: foto,
		IDExterno: "abc", Decisao: "liberar", Motivo: "conferido", UsuarioID: usuario}}); err == nil {
		t.Fatal("gravou revisão no registro de outro tenant")
	}
	if n, err := q.LiberarRevisao(t.Context(), LiberarRevisaoParams{TenantID: b, FotografiaID: foto,
		Ids: []string{"abc"}}); err != nil || n != 0 {
		t.Fatalf("outro tenant liberou %d (%v)", n, err)
	}
}
