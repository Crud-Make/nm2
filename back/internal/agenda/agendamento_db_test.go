package agenda

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

func contatoDe(t *testing.T, pool *pgxpool.Pool, e escritorio) pgtype.UUID {
	t.Helper()
	var c pgtype.UUID
	if err := pool.QueryRow(t.Context(), "SELECT contato_id FROM conversas WHERE id = $1", e.conversa).Scan(&c); err != nil {
		t.Fatal(err)
	}
	return c
}

func novoLink(t *testing.T, q *db.Queries, pool *pgxpool.Pool, e escritorio) db.LinksAgendamento {
	t.Helper()
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(token)
	l, err := q.CriarLinkAgendamento(t.Context(), db.CriarLinkAgendamentoParams{
		TenantID: e.tenant, TokenHash: hash[:], ContatoID: contatoDe(t, pool, e), ConversaID: e.conversa, CriadoPor: "ia"})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func TestAgendamento_TenantNaoLeOutro(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	if _, err := q.SalvarConfigAgendamento(t.Context(), db.SalvarConfigAgendamentoParams{
		TenantID: a.tenant, DiasSemana: []int32{1, 2}, Abre: pgtype.Time{Microseconds: 8 * 3600e6, Valid: true},
		Fecha: pgtype.Time{Microseconds: 17 * 3600e6, Valid: true}, Preferido: []byte("[]"), DuracaoMin: 30,
		AntecedenciaMin: 60, HorizonteDias: 10, AtualizadoPor: a.admin}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.BuscarConfigAgendamento(t.Context(), b.tenant); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B leu a configuração de A: %v", err)
	}
	l := novoLink(t, q, pool, a)
	inicio := time.Now().Add(72 * time.Hour).Truncate(time.Hour)
	at, err := q.InserirAtendimentoMarcado(t.Context(), db.InserirAtendimentoMarcadoParams{TenantID: a.tenant,
		ContatoID: l.ContatoID, Inicio: ts(inicio), Fim: ts(inicio.Add(30 * time.Minute)), Modalidade: "presencial", LinkID: l.ID})
	if err != nil {
		t.Fatal(err)
	}
	ocupB, err := q.ListarOcupados(t.Context(), db.ListarOcupadosParams{TenantID: b.tenant, De: ts(inicio.Add(-time.Hour)),
		Ate: ts(inicio.Add(time.Hour)), DuracaoMin: 30})
	if err != nil || len(ocupB) != 0 {
		t.Fatalf("B viu ocupado de A: %v %v", ocupB, err)
	}
	ocupA, err := q.ListarOcupados(t.Context(), db.ListarOcupadosParams{TenantID: a.tenant, De: ts(inicio.Add(-time.Hour)),
		Ate: ts(inicio.Add(time.Hour)), DuracaoMin: 30})
	if err != nil || len(ocupA) != 1 {
		t.Fatalf("A deveria ver 1 ocupado: %v %v", ocupA, err)
	}
	if n, err := q.MarcarLinkUsado(t.Context(), db.MarcarLinkUsadoParams{TenantID: b.tenant, ID: l.ID, AtendimentoID: at.ID}); err != nil || n != 0 {
		t.Fatalf("B marcou link de A: %d %v", n, err)
	}
	if n, _ := q.MarcarLinkUsado(t.Context(), db.MarcarLinkUsadoParams{TenantID: a.tenant, ID: l.ID, AtendimentoID: at.ID}); n != 1 {
		t.Fatal("A deveria marcar o próprio link")
	}
	if n, _ := q.MarcarLinkUsado(t.Context(), db.MarcarLinkUsadoParams{TenantID: a.tenant, ID: l.ID, AtendimentoID: at.ID}); n != 0 {
		t.Fatal("link usado duas vezes")
	}
	achado, err := q.BuscarLinkPorToken(t.Context(), l.TokenHash)
	if err != nil || achado.TenantID != a.tenant {
		t.Fatalf("token deveria levar ao tenant A: %v", err)
	}
}

// Duas reservas do mesmo horário ao mesmo tempo: com o lock por tenant, só uma grava.
func TestAgendamento_ReservaConcorrente(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	links := []db.LinksAgendamento{novoLink(t, q, pool, e), novoLink(t, q, pool, e)}
	inicio := time.Now().Add(96 * time.Hour).Truncate(time.Hour)
	var wg sync.WaitGroup
	erros := make([]error, len(links))
	for i, l := range links {
		wg.Go(func() { erros[i] = reservar(t, pool, e.tenant, l, inicio) })
	}
	wg.Wait()
	ok := 0
	for _, err := range erros {
		var pg *pgconn.PgError
		switch {
		case err == nil:
			ok++
		case errors.Is(err, errOcupado), errors.As(err, &pg) && pg.Code == "23P01":
		default:
			t.Fatal(err)
		}
	}
	if ok != 1 {
		t.Fatalf("reservas gravadas = %d, esperado 1", ok)
	}
}

var errOcupado = errors.New("ocupado")

func reservar(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, l db.LinksAgendamento, inicio time.Time) error {
	tx, err := pool.Begin(t.Context())
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	q := db.New(tx)
	if err := q.TravarAgendaTenant(t.Context(), tenant); err != nil {
		return err
	}
	fim := inicio.Add(30 * time.Minute)
	ocup, err := q.ListarOcupados(t.Context(), db.ListarOcupadosParams{TenantID: tenant, De: ts(inicio), Ate: ts(fim), DuracaoMin: 30})
	if err != nil {
		return err
	}
	if len(ocup) > 0 {
		return errOcupado
	}
	at, err := q.InserirAtendimentoMarcado(t.Context(), db.InserirAtendimentoMarcadoParams{TenantID: tenant,
		ContatoID: l.ContatoID, Inicio: ts(inicio), Fim: ts(fim), Modalidade: "telefone", LinkID: l.ID})
	if err != nil {
		return err
	}
	if _, err := q.MarcarLinkUsado(t.Context(), db.MarcarLinkUsadoParams{TenantID: tenant, ID: l.ID, AtendimentoID: at.ID}); err != nil {
		return err
	}
	return tx.Commit(t.Context())
}

// O EXCLUDE segura sobreposição mesmo sem o lock.
func TestAgendamento_ExcludeBarraSobreposicao(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	l1, l2 := novoLink(t, q, pool, e), novoLink(t, q, pool, e)
	inicio := time.Now().Add(120 * time.Hour).Truncate(time.Hour)
	p := db.InserirAtendimentoMarcadoParams{TenantID: e.tenant, ContatoID: l1.ContatoID, Inicio: ts(inicio),
		Fim: ts(inicio.Add(30 * time.Minute)), Modalidade: "presencial", LinkID: l1.ID}
	if _, err := q.InserirAtendimentoMarcado(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	p.LinkID, p.Inicio = l2.ID, ts(inicio.Add(15*time.Minute))
	var pg *pgconn.PgError
	if _, err := q.InserirAtendimentoMarcado(t.Context(), p); !errors.As(err, &pg) || pg.Code != "23P01" {
		t.Fatalf("esperado 23P01, veio %v", err)
	}
}
