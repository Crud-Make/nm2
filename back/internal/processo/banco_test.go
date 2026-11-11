package processo

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Cenários da parte A da spec 004: idempotência do e-mail e do processo, cursor e isolamento entre escritórios.

func novoTenant(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func cnjAleatorio(t *testing.T) string {
	t.Helper()
	n, err := rand.Int(rand.Reader, big.NewInt(1e18))
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%020d", n)
}

// lerEmail faz o que a leitura faz com um e-mail: garante o processo e grava a movimentação na mesma transação.
func lerEmail(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, cnj, emailID string) (pgtype.UUID, int64, error) {
	t.Helper()
	var processo pgtype.UUID
	var gravadas int64
	err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		p, err := q.GarantirProcesso(t.Context(), db.GarantirProcessoParams{TenantID: tenant, NumeroCnj: cnj})
		if err != nil {
			return err
		}
		processo = p.ID
		_, err = q.GravarMovimentacaoEmail(t.Context(), db.GravarMovimentacaoEmailParams{
			TenantID: tenant, ProcessoID: p.ID, EmailIDExterno: emailID,
			Remetente: "intimacao@tjsp.jus.br", Assunto: "Movimentação", Texto: "Juntada de petição",
			RecebidoEm: pgtype.Timestamptz{Time: time.Now(), Valid: true},
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // já gravada
		}
		gravadas = 1
		return err
	})
	return processo, gravadas, err
}

func TestLeitura_MesmoEmailEmLeiturasSimultaneasGravaUmaMovimentacao(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	cnj := cnjAleatorio(t)

	const leituras = 8
	processos := make([]pgtype.UUID, leituras)
	gravadas := make([]int64, leituras)
	var wg sync.WaitGroup
	for i := range leituras {
		wg.Go(func() {
			var err error
			processos[i], gravadas[i], err = lerEmail(t, pool, tenant, cnj, "email-1")
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	var total int64
	for i := range leituras {
		total += gravadas[i]
		if processos[i] != processos[0] {
			t.Fatalf("o mesmo CNJ devia dar o mesmo processo: %v e %v", processos[0], processos[i])
		}
	}
	if total != 1 {
		t.Fatalf("gravou %d movimentações, devia gravar 1", total)
	}
	movs, err := db.New(pool).LinhaDoTempo(t.Context(), db.LinhaDoTempoParams{TenantID: tenant, ProcessoID: processos[0]})
	if err != nil || len(movs) != 1 {
		t.Fatalf("movimentações do processo: %d, %v", len(movs), err)
	}
}

func TestAvancarCursor_SoAvancaDeOndeALeituraPartiu(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	q := db.New(pool)
	conta := db.SalvarContaEmailParams{TenantID: tenant, Provedor: "outlook", Endereco: "escritorio@outlook.com", TokenCifrado: []byte{1}}
	if err := q.SalvarContaEmail(t.Context(), conta); err != nil {
		t.Fatal(err)
	}

	avancar := func(anterior pgtype.Text, novo string) int64 {
		n, err := q.AvancarCursor(t.Context(), db.AvancarCursorParams{TenantID: tenant, Provedor: "outlook", Anterior: anterior, Novo: novo})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if avancar(pgtype.Text{}, "c1") != 1 {
		t.Fatal("a primeira leitura devia avançar o cursor")
	}
	if avancar(pgtype.Text{}, "c2") != 0 {
		t.Fatal("leitura que partiu de um cursor velho não pode avançar")
	}

	conta.TokenCifrado = []byte{2}
	if err := q.SalvarContaEmail(t.Context(), conta); err != nil {
		t.Fatal(err)
	}
	lida, err := q.LerContaEmail(t.Context(), db.LerContaEmailParams{TenantID: tenant, Provedor: "outlook"})
	if err != nil || lida.CursorDelta.String != "c1" || lida.TokenCifrado[0] != 2 {
		t.Fatalf("renovar o token da mesma caixa devia manter o cursor: %+v, %v", lida, err)
	}
}

func TestIsolamento_EscritorioANaoLeDadosDoB(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	cnj := cnjAleatorio(t)
	q := db.New(pool)

	if err := q.SalvarContaEmail(t.Context(), db.SalvarContaEmailParams{
		TenantID: b, Provedor: "outlook", Endereco: "b@outlook.com", TokenCifrado: []byte{1},
	}); err != nil {
		t.Fatal(err)
	}
	processoB, _, err := lerEmail(t, pool, b, cnj, "email-b")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := q.LerContaEmail(t.Context(), db.LerContaEmailParams{TenantID: a, Provedor: "outlook"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A leu a conta de e-mail do B: %v", err)
	}
	movs, err := q.LinhaDoTempo(t.Context(), db.LinhaDoTempoParams{TenantID: a, ProcessoID: processoB})
	if err != nil || len(movs) != 0 {
		t.Fatalf("A leu %d movimentações do B: %v", len(movs), err)
	}
	processoA, gravadas, err := lerEmail(t, pool, a, cnj, "email-b")
	if err != nil || processoA == processoB || gravadas != 1 {
		t.Fatalf("o mesmo CNJ e e-mail no A deviam ser dados do A: %v, %d, %v", processoA, gravadas, err)
	}
}
