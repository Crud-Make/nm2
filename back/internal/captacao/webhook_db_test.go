package captacao

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// destinoComEntrega cria um escritório com um destino e uma entrega pendente só deste teste.
func destinoComEntrega(t *testing.T, pool *pgxpool.Pool) (tenant, destino, entrega, idEntrega pgtype.UUID) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	d, err := q.CriarDestinoWebhook(t.Context(), db.CriarDestinoWebhookParams{
		TenantID: tenant, Nome: "ERP", Url: "https://erp.exemplo/hook", Eventos: []string{"lead.criado.v1"}, SegredoCifrado: []byte("x"), Ativo: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(t.Context(), "SELECT uuidv7()").Scan(&idEntrega); err != nil {
		t.Fatal(err)
	}
	criadas, err := inserirEntrega(t, q, tenant, d.ID, idEntrega)
	if err != nil || len(criadas) != 1 {
		t.Fatal(criadas, err)
	}
	return tenant, d.ID, criadas[0].ID, idEntrega
}

func TestWebhook_TenantNaoLeNemAlteraOutro(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, _, _, _ := destinoComEntrega(t, pool)
	_, destinoB, entregaB, _ := destinoComEntrega(t, pool)
	ctx := t.Context()

	if lista, err := q.ListarDestinosWebhook(ctx, a); err != nil || len(lista) != 1 || lista[0].ID == destinoB {
		t.Fatalf("lista do A: %v %v", lista, err)
	}
	if _, err := q.DestinoWebhook(ctx, db.DestinoWebhookParams{TenantID: a, ID: destinoB}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A leu destino do B: %v", err)
	}
	if _, err := q.EntregaWebhook(ctx, db.EntregaWebhookParams{TenantID: a, ID: entregaB}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A leu entrega do B: %v", err)
	}
	if l, err := q.ListarEntregasWebhook(ctx, db.ListarEntregasWebhookParams{TenantID: a, DestinoID: destinoB}); err != nil || len(l) != 0 {
		t.Fatalf("A listou entregas do B: %v %v", l, err)
	}
	if ids, err := q.DestinosWebhookPorEvento(ctx, db.DestinosWebhookPorEventoParams{TenantID: a, Evento: "lead.criado.v1"}); err != nil || len(ids) != 1 || ids[0].ID == destinoB {
		t.Fatalf("evento do A achou destino do B: %v %v", ids, err)
	}
	alteracoes := map[string]func() (int64, error){
		"apagar": func() (int64, error) {
			return q.ApagarDestinoWebhook(ctx, db.ApagarDestinoWebhookParams{TenantID: a, ID: destinoB})
		},
		"pausar": func() (int64, error) {
			return q.PausarDestinoWebhook(ctx, db.PausarDestinoWebhookParams{TenantID: a, ID: destinoB})
		},
		"segredo": func() (int64, error) {
			return q.TrocarSegredoDestinoWebhook(ctx, db.TrocarSegredoDestinoWebhookParams{TenantID: a, ID: destinoB, SegredoCifrado: []byte("y")})
		},
		"entregue": func() (int64, error) {
			return q.MarcarEntregaEntregue(ctx, db.MarcarEntregaEntregueParams{TenantID: a, ID: entregaB, StatusHttp: pgtype.Int4{Int32: 200, Valid: true}})
		},
		"reenviar": func() (int64, error) {
			_, err := q.ReenfileirarEntregaWebhook(ctx, db.ReenfileirarEntregaWebhookParams{TenantID: a, ID: entregaB, Corpo: []byte(`{}`)})
			if errors.Is(err, pgx.ErrNoRows) {
				return 0, nil
			}
			return 1, err
		},
	}
	for nome, alterar := range alteracoes {
		if n, err := alterar(); err != nil || n != 0 {
			t.Fatalf("%s: A alterou o B (%d linhas, %v)", nome, n, err)
		}
	}
}

func TestWebhook_EntregaRepetidaNaoDuplica(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	tenant, destino, _, idEntrega := destinoComEntrega(t, pool)

	if criadas, err := inserirEntrega(t, q, tenant, destino, idEntrega); err != nil || len(criadas) != 0 {
		t.Fatalf("repetida deveria não devolver linha: %v %v", criadas, err)
	}
	if l, err := q.ListarEntregasWebhook(t.Context(), db.ListarEntregasWebhookParams{TenantID: tenant, DestinoID: destino}); err != nil || len(l) != 1 {
		t.Fatalf("esperava 1 entrega: %d %v", len(l), err)
	}
}

// inserirEntrega grava pelo insert em lote uma entrega pendente com corpo vazio.
func inserirEntrega(t *testing.T, q *db.Queries, tenant, destino, idEntrega pgtype.UUID) ([]db.InserirEntregasWebhookRow, error) {
	t.Helper()
	lote := `[{"destino_id":"` + destino.String() + `","id_entrega":"` + idEntrega.String() + `","corpo":{},"status":"pendente"}]`
	return q.InserirEntregasWebhook(t.Context(), db.InserirEntregasWebhookParams{TenantID: tenant, Evento: "lead.criado.v1", Lote: []byte(lote)})
}
