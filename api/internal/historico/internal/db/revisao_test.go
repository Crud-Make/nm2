package db

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 094, Fase 2, item 4: a lista de revisão traz só os sanitizados ou a revisar, com a última decisão; liberar tira
// o a_revisar; nada cruza de tenant.
func TestRevisaoDosSanitizados(t *testing.T) {
	pool := testebanco.Pool(t)
	q := New(pool)
	ctx := t.Context()
	a, foto := fotografiaDeTeste(t, pool, novoSha(t, pool))
	b, _ := fotografiaDeTeste(t, pool, novoSha(t, pool))
	if _, err := pool.Exec(ctx, `UPDATE permissoes_registros_historicos SET a_revisar = true
		WHERE tenant_id = $1 AND id_externo = 'abc'`, a); err != nil {
		t.Fatal(err)
	}
	listar := ListarRegistrosEmRevisaoParams{TenantID: a, FotografiaID: foto, Situacao: "a_revisar", Limite: 10}
	itens, err := q.ListarRegistrosEmRevisao(ctx, listar)
	if err != nil || len(itens) != 1 || itens[0].IDExterno != "abc" || !itens[0].ARevisar ||
		itens[0].UltimaDecisao != "" || itens[0].UltimaEm.Valid || !strings.Contains(string(itens[0].Dados), `"espaco"`) {
		t.Fatalf("a revisar: %+v (%v)", itens, err)
	}
	listar.TenantID = b
	if itens, err := q.ListarRegistrosEmRevisao(ctx, listar); err != nil || len(itens) != 0 {
		t.Fatalf("outro tenant listou a revisão do A: %+v (%v)", itens, err)
	}

	usuario := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	revisao := GravarRevisaoParams{TenantID: b, FotografiaID: foto, IDExterno: "abc", Decisao: "liberar",
		Motivo: "conferido", UsuarioID: usuario}
	if _, err := q.GravarRevisao(ctx, []GravarRevisaoParams{revisao}); err == nil {
		t.Fatal("gravou revisão no registro de outro tenant")
	}
	if n, err := q.LiberarRevisao(ctx, LiberarRevisaoParams{TenantID: b, FotografiaID: foto, Ids: []string{"abc"}}); err != nil || n != 0 {
		t.Fatalf("outro tenant liberou %d (%v)", n, err)
	}
	revisao.TenantID = a
	if n, err := q.GravarRevisao(ctx, []GravarRevisaoParams{revisao}); err != nil || n != 1 {
		t.Fatalf("gravar revisão: %d (%v)", n, err)
	}
	if n, err := q.LiberarRevisao(ctx, LiberarRevisaoParams{TenantID: a, FotografiaID: foto,
		Ids: []string{"abc", "nao-existe"}}); err != nil || n != 1 {
		t.Fatalf("liberar: %d (%v)", n, err)
	}

	listar.TenantID = a
	if itens, err := q.ListarRegistrosEmRevisao(ctx, listar); err != nil || len(itens) != 0 {
		t.Fatalf("liberado continuou a revisar: %+v (%v)", itens, err)
	}
	listar.Situacao = "revisados"
	itens, err = q.ListarRegistrosEmRevisao(ctx, listar)
	if err != nil || len(itens) != 1 || itens[0].ARevisar || itens[0].UltimaDecisao != "liberar" ||
		itens[0].UltimoMotivo != "conferido" || itens[0].UltimoUsuarioID != usuario {
		t.Fatalf("revisados: %+v (%v)", itens, err)
	}
	listar.Situacao, listar.Depois = "todos", "abc"
	if itens, err := q.ListarRegistrosEmRevisao(ctx, listar); err != nil || len(itens) != 0 {
		t.Fatalf("keyset depois de abc: %+v (%v)", itens, err)
	}
}
