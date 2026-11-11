package db_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

func preparar(t *testing.T) (*db.Queries, pgx.Tx, pgtype.UUID, pgtype.UUID) {
	t.Helper()
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	return db.New(tx), tx, novoTenant(t, tx), novoTenant(t, tx)
}

func novoTenant(t *testing.T, tx pgx.Tx) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := tx.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('eventos') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func publicar(t *testing.T, q *db.Queries, tenant pgtype.UUID, chave string) pgtype.UUID {
	t.Helper()
	novo, err := q.PublicarEvento(t.Context(), db.PublicarEventoParams{
		TenantID: tenant, Nome: "contato.criado.v1", Chave: chave, Dados: []byte(`{}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	return novo.ID
}

func TestPublicarRepetidoNaoDuplica(t *testing.T) {
	q, _, a, b := preparar(t)
	publicar(t, q, a, "c1")
	_, err := q.PublicarEvento(t.Context(), db.PublicarEventoParams{
		TenantID: a, Nome: "contato.criado.v1", Chave: "c1", Dados: []byte(`{}`),
	})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("repetido deveria devolver ErrNoRows, veio %v", err)
	}
	publicar(t, q, b, "c1") // mesma chave em outro tenant é outro fato
}

func TestNomeForaDoPadraoRecusado(t *testing.T) {
	q, _, a, _ := preparar(t)
	_, err := q.PublicarEvento(t.Context(), db.PublicarEventoParams{
		TenantID: a, Nome: "ContatoCriado", Chave: "c1", Dados: []byte(`{}`),
	})
	if err == nil {
		t.Fatal("nome fora do padrão entidade.fato.vN deveria falhar no CHECK")
	}
}

func TestTenantNaoLeNemMarcaEventoDeOutro(t *testing.T) {
	q, _, a, b := preparar(t)
	id := publicar(t, q, a, "c1")
	if _, err := q.BuscarEvento(t.Context(), db.BuscarEventoParams{TenantID: b, ID: id}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("tenant B leu evento de A: %v", err)
	}
	n, err := q.MarcarDistribuido(t.Context(), db.MarcarDistribuidoParams{TenantID: b, ID: id})
	if err != nil || n != 0 {
		t.Fatalf("tenant B marcou evento de A: n=%d err=%v", n, err)
	}
	n, err = q.MarcarDistribuido(t.Context(), db.MarcarDistribuidoParams{TenantID: a, ID: id})
	if err != nil || n != 1 {
		t.Fatalf("marcar: n=%d err=%v", n, err)
	}
	if n, _ = q.MarcarDistribuido(t.Context(), db.MarcarDistribuidoParams{TenantID: a, ID: id}); n != 0 {
		t.Fatal("marcar duas vezes deveria mudar 0 linhas")
	}
}

func TestLimpezaApagaSoDistribuidosAntigos(t *testing.T) {
	q, tx, a, _ := preparar(t)
	velhoDistribuido := publicar(t, q, a, "1")
	velhoPendente := publicar(t, q, a, "2")
	novoDistribuido := publicar(t, q, a, "3")
	if _, err := tx.Exec(t.Context(), `UPDATE eventos SET criado_em = now() - interval '40 days' WHERE id = ANY($1)`,
		[]pgtype.UUID{velhoDistribuido, velhoPendente}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []pgtype.UUID{velhoDistribuido, novoDistribuido} {
		if _, err := q.MarcarDistribuido(t.Context(), db.MarcarDistribuidoParams{TenantID: a, ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	corte := pgtype.Timestamptz{Time: time.Now().Add(-30 * 24 * time.Hour), Valid: true}
	n, err := q.ApagarDistribuidosAntes(t.Context(), db.ApagarDistribuidosAntesParams{Corte: corte, Limite: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if n < 1 {
		t.Fatalf("apagou %d", n)
	}
	if _, err := q.BuscarEvento(t.Context(), db.BuscarEventoParams{TenantID: a, ID: velhoDistribuido}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("distribuído antigo deveria ter sido apagado")
	}
	for _, id := range []pgtype.UUID{velhoPendente, novoDistribuido} {
		if _, err := q.BuscarEvento(t.Context(), db.BuscarEventoParams{TenantID: a, ID: id}); err != nil {
			t.Fatalf("evento que não devia ser apagado sumiu: %v", err)
		}
	}
}
