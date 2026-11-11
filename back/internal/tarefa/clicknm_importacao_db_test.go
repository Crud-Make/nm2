package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-K contra o Postgres: uma importação ativa por tenant, Idempotency-Key, isolamento de tenant, mapa
// idempotente das Importar* e o CHECK de origem importacao (0138).

func novaImportacao(t *testing.T, q *db.Queries, tenant pgtype.UUID, chave pgtype.UUID) (pgtype.UUID, error) {
	t.Helper()
	return q.CriarImportacao(t.Context(), db.CriarImportacaoParams{TenantID: tenant, Fonte: "clickup",
		WorkspaceID: "9001", WorkspaceNome: "Escritório", TokenCifrado: []byte("cifrado"), Chave: chave})
}

func violou(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.ConstraintName == constraint
}

func TestImportacaoUmaAtivaPorTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	chave := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}

	primeira, err := novaImportacao(t, q, a.tenant, chave)
	if err != nil {
		t.Fatal(err)
	}
	// A mesma Idempotency-Key não cria outra: sem linha, e a chave devolve a primeira.
	if _, err := novaImportacao(t, q, a.tenant, chave); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("mesma chave: %v, queria sem linha", err)
	}
	if id, err := q.ImportacaoPorChave(ctx, db.ImportacaoPorChaveParams{TenantID: a.tenant, Chave: chave}); err != nil || id != primeira {
		t.Fatalf("por chave: %v (%v)", id, err)
	}
	if _, err := novaImportacao(t, q, a.tenant, pgtype.UUID{}); !violou(err, "uq_importacoes_ativa") {
		t.Fatalf("segunda ativa no tenant: %v, queria uq_importacoes_ativa", err)
	}
	if _, err := novaImportacao(t, q, b.tenant, pgtype.UUID{}); err != nil {
		t.Fatalf("outro tenant tem a sua: %v", err)
	}
	if ativa, err := q.ImportacaoAtiva(ctx, a.tenant); err != nil || ativa != primeira {
		t.Fatalf("ativa: %v (%v)", ativa, err)
	}

	falharERetomar(t, q, a.tenant, primeira)
}

// falharERetomar: a que falhou libera a vaga; retomar com outra ativa é 23505; sem token não retoma.
func falharERetomar(t *testing.T, q *db.Queries, tenant, primeira pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	a := escritorio{tenant: tenant}
	// Falhou: libera a vaga; motivo só com falhou (CHECK).
	if n, err := q.MudarEstadoImportacao(ctx, db.MudarEstadoImportacaoParams{TenantID: a.tenant, ID: primeira,
		Estado: "falhou", Motivo: pgtype.Text{String: "token_invalido", Valid: true}, De: []string{"na_fila", "rodando"}}); err != nil || n != 1 {
		t.Fatalf("falhar: %d (%v)", n, err)
	}
	segunda, err := novaImportacao(t, q, a.tenant, pgtype.UUID{})
	if err != nil {
		t.Fatalf("nova depois da que falhou: %v", err)
	}
	if _, err := q.RetomarImportacao(ctx, db.RetomarImportacaoParams{TenantID: a.tenant, ID: primeira}); !violou(err, "uq_importacoes_ativa") {
		t.Fatalf("retomar com outra ativa: %v, queria uq_importacoes_ativa", err)
	}
	// Sem token não retoma.
	if _, err := q.MudarEstadoImportacao(ctx, db.MudarEstadoImportacaoParams{TenantID: a.tenant, ID: segunda,
		Estado: "concluida", De: []string{"na_fila"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.ApagarTokenImportacao(ctx, db.ApagarTokenImportacaoParams{TenantID: a.tenant, ID: primeira}); err != nil {
		t.Fatal(err)
	}
	if n, err := q.RetomarImportacao(ctx, db.RetomarImportacaoParams{TenantID: a.tenant, ID: primeira}); err != nil || n != 0 {
		t.Fatalf("retomar sem token: %d (%v), queria 0", n, err)
	}
	// Com token novo e a concluída fora: volta para a fila.
	if n, err := q.RetomarImportacao(ctx, db.RetomarImportacaoParams{TenantID: a.tenant, ID: primeira, TokenCifrado: []byte("novo")}); err != nil || n != 1 {
		t.Fatalf("retomar com token novo: %d (%v)", n, err)
	}
}

func TestImportacaoTenantANaoVeB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	idB, err := novaImportacao(t, q, b.tenant, pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.BuscarImportacao(ctx, db.BuscarImportacaoParams{TenantID: a.tenant, ID: idB}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("A buscou a de B: %v", err)
	}
	if _, err := q.TravarImportacao(ctx, db.TravarImportacaoParams{TenantID: a.tenant, ID: idB}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("A travou a de B: %v", err)
	}
	if lista, err := q.ListarImportacoes(ctx, a.tenant); err != nil || len(lista) != 0 {
		t.Errorf("A listou %d (%v)", len(lista), err)
	}
	for nome, mexer := range map[string]func() (int64, error){
		"apagar token": func() (int64, error) {
			return q.ApagarTokenImportacao(ctx, db.ApagarTokenImportacaoParams{TenantID: a.tenant, ID: idB})
		},
		"retomar": func() (int64, error) {
			return q.RetomarImportacao(ctx, db.RetomarImportacaoParams{TenantID: a.tenant, ID: idB, TokenCifrado: []byte("x")})
		},
		"mudar estado": func() (int64, error) {
			return q.MudarEstadoImportacao(ctx, db.MudarEstadoImportacaoParams{TenantID: a.tenant, ID: idB,
				Estado: "falhou", Motivo: pgtype.Text{String: "x", Valid: true}, De: []string{"na_fila"}})
		},
		"gravar relatório": func() (int64, error) {
			return q.GravarRelatorioImportacao(ctx, db.GravarRelatorioImportacaoParams{TenantID: a.tenant, ID: idB, Relatorio: []byte(`{}`)})
		},
	} {
		if n, err := mexer(); err != nil || n != 0 {
			t.Errorf("A conseguiu %s na de B: %d (%v)", nome, n, err)
		}
	}
	mapaDeBNaoApareceParaA(t, q, a.tenant, b.tenant, idB, b.usuario)
}

func mapaDeBNaoApareceParaA(t *testing.T, q *db.Queries, a, b, idB, interno pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	if err := q.GravarMapa(ctx, db.GravarMapaParams{TenantID: b, Fonte: "clickup", Tipo: "status", ImportacaoID: idB,
		IdsExternos: []string{"s1"}, IdsInternos: []pgtype.UUID{interno}}); err != nil {
		t.Fatal(err)
	}
	if m, err := q.MapaDosExternos(ctx, db.MapaDosExternosParams{TenantID: a, Fonte: "clickup", Tipo: "status",
		IdsExternos: []string{"s1"}}); err != nil || len(m) != 0 {
		t.Errorf("A viu o mapa de B: %v (%v)", m, err)
	}
	if _, err := q.ProximoDoMapa(ctx, db.ProximoDoMapaParams{TenantID: a, Fonte: "clickup", Tipo: "status", ImportacaoID: idB}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("A percorreu o mapa de B: %v", err)
	}
	if p, err := q.ProximoDoMapa(ctx, db.ProximoDoMapaParams{TenantID: b, Fonte: "clickup", Tipo: "status", ImportacaoID: idB}); err != nil || p.IDExterno != "s1" {
		t.Errorf("B percorrer o seu mapa: %v (%v)", p, err)
	}
	// O job da B ainda a vê.
	if r, err := q.TravarImportacao(ctx, db.TravarImportacaoParams{TenantID: b, ID: idB}); err != nil || string(r.TokenCifrado) != "cifrado" {
		t.Errorf("B travar a sua: %v", err)
	}
}
