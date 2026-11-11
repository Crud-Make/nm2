package db_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

type base struct {
	tenant, cliente pgtype.UUID
}

func novaBase(t *testing.T, q db.DBTX) base {
	t.Helper()
	var b base
	if err := q.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('orquestrador') RETURNING id`).Scan(&b.tenant); err != nil {
		t.Fatal(err)
	}
	if err := q.QueryRow(t.Context(), `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Ana') RETURNING id`, b.tenant).Scan(&b.cliente); err != nil {
		t.Fatal(err)
	}
	return b
}

func uuidNovo(t *testing.T, q db.DBTX) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := q.QueryRow(t.Context(), `SELECT uuidv7()`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func criar(t *testing.T, q *db.Queries, b base, fato pgtype.UUID) (db.Proposta, error) {
	t.Helper()
	return q.CriarProposta(t.Context(), db.CriarPropostaParams{
		TenantID: b.tenant, Regra: "prazo_vencendo", FatoID: fato, ClienteID: b.cliente,
		Ferramenta: "enviarMensagem", Motivo: "prazo vence amanhã",
	})
}

func emTx(t *testing.T) (pgx.Tx, *db.Queries) {
	t.Helper()
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	return tx, db.New(tx)
}

func decidir(t *testing.T, q *db.Queries, p db.Proposta, status string) error {
	t.Helper()
	_, err := q.DecidirProposta(t.Context(), db.DecidirPropostaParams{TenantID: p.TenantID, ID: p.ID, Status: status})
	return err
}

func TestPropostaUmaPorFatoENadaDepoisDeDecidida(t *testing.T) {
	tx, q := emTx(t)
	b := novaBase(t, tx)
	fato := uuidNovo(t, tx)

	p, err := criar(t, q, b, fato)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := criar(t, q, b, fato); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("repetida aberta deveria ser ignorada, veio %v", err)
	}
	if err := decidir(t, q, p, "recusada"); err != nil {
		t.Fatal(err)
	}
	if _, err := criar(t, q, b, fato); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("depois de recusada não propõe de novo, veio %v", err)
	}

	aprovado := uuidNovo(t, tx)
	pa, err := criar(t, q, b, aprovado)
	if err != nil {
		t.Fatal(err)
	}
	if err := decidir(t, q, pa, "aprovada"); err != nil {
		t.Fatal(err)
	}
	if _, err := criar(t, q, b, aprovado); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("depois de aprovada não propõe de novo, veio %v", err)
	}

	outro := uuidNovo(t, tx)
	p2, err := criar(t, q, b, outro)
	if err != nil {
		t.Fatal(err)
	}
	if err := decidir(t, q, p2, "nao_se_aplica"); err != nil {
		t.Fatal(err)
	}
	if _, err := criar(t, q, b, outro); err != nil {
		t.Fatalf("depois de não se aplica o fato pode voltar a propor: %v", err)
	}
}

func TestDecisaoConcorrenteSoUmaVence(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	b := novaBase(t, pool)
	p, err := criar(t, q, b, uuidNovo(t, pool))
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	erros := make(chan error, 2)
	for range 2 {
		wg.Go(func() { erros <- decidir(t, q, p, "aprovada") })
	}
	wg.Wait()
	close(erros)
	venceu, perdeu := 0, 0
	for err := range erros {
		switch {
		case err == nil:
			venceu++
		case errors.Is(err, pgx.ErrNoRows):
			perdeu++
		default:
			t.Fatal(err)
		}
	}
	if venceu != 1 || perdeu != 1 {
		t.Fatalf("venceu=%d perdeu=%d, esperado 1 e 1", venceu, perdeu)
	}
}

func TestPropostasIsolamentoDeTenant(t *testing.T) {
	tx, q := emTx(t)
	a, b := novaBase(t, tx), novaBase(t, tx)
	pb, err := criar(t, q, b, uuidNovo(t, tx))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := criar(t, q, a, pb.FatoID); err != nil {
		t.Fatalf("mesmo fato em outro tenant é outra proposta: %v", err)
	}

	lista, err := q.ListarPropostas(t.Context(), db.ListarPropostasParams{TenantID: a.tenant, Status: "aberta"})
	if err != nil || len(lista) != 1 || lista[0].Proposta.TenantID != a.tenant {
		t.Fatalf("A só vê a própria: %v %v", lista, err)
	}
	if _, err := q.BuscarProposta(t.Context(), db.BuscarPropostaParams{TenantID: a.tenant, ID: pb.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A não busca a de B, veio %v", err)
	}
	if err := decidir(t, q, db.Proposta{TenantID: a.tenant, ID: pb.ID}, "aprovada"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A não decide a de B, veio %v", err)
	}
}

func TestApagarDecisoesAntigas(t *testing.T) {
	tx, q := emTx(t)
	b := novaBase(t, tx)
	p, err := criar(t, q, b, uuidNovo(t, tx))
	if err != nil {
		t.Fatal(err)
	}
	registrar := func(proposta pgtype.UUID, resultado string) {
		if err := q.RegistrarDecisao(t.Context(), db.RegistrarDecisaoParams{
			TenantID: b.tenant, EventoID: uuidNovo(t, tx), Regra: "prazo_vencendo", Resultado: resultado, PropostaID: proposta,
		}); err != nil {
			t.Fatal(err)
		}
	}
	registrar(pgtype.UUID{}, "nada_a_fazer")
	registrar(pgtype.UUID{}, "nada_a_fazer")
	registrar(p.ID, "propos")
	if _, err := tx.Exec(t.Context(), `UPDATE decisoes_orquestrador SET criada_em = now() - interval '31 days' WHERE tenant_id = $1`, b.tenant); err != nil {
		t.Fatal(err)
	}
	registrar(pgtype.UUID{}, "nada_a_fazer")

	n, err := q.ApagarDecisoesAntigas(t.Context(), 1000)
	if err != nil || n < 2 {
		t.Fatalf("apagou %d: %v", n, err)
	}
	var sobrou int
	if err := tx.QueryRow(t.Context(), `SELECT count(*) FROM decisoes_orquestrador WHERE tenant_id = $1`, b.tenant).Scan(&sobrou); err != nil {
		t.Fatal(err)
	}
	if sobrou != 2 {
		t.Fatalf("ficam a da proposta e a recente, sobraram %d", sobrou)
	}
}
