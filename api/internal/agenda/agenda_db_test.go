package agenda

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

type escritorio struct {
	tenant, admin, conversa pgtype.UUID
}

// novoEscritorio cria tenant, admin e uma conversa só deste teste.
func novoEscritorio(t *testing.T, pool *pgxpool.Pool) escritorio {
	t.Helper()
	var e escritorio
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, 'admin-' || uuidv7() || '@teste.local', 'Ana', 'admin', 'x' FROM t RETURNING tenant_id, id),
		c AS (INSERT INTO contatos (tenant_id, canal, id_externo) SELECT id, 'whatsapp', '5511' FROM t RETURNING tenant_id, id),
		v AS (INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
			SELECT tenant_id, id, 'whatsapp', now() FROM c RETURNING id)
		SELECT t.id, u.id, v.id FROM t, u, v`).Scan(&e.tenant, &e.admin, &e.conversa)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func (e escritorio) marcar(t *testing.T, q *db.Queries, chave pgtype.UUID) (db.Reunio, error) {
	t.Helper()
	inicio := time.Now().Add(48 * time.Hour)
	return q.InserirReuniao(t.Context(), db.InserirReuniaoParams{
		TenantID: e.tenant, ConversaID: e.conversa, EventoGoogleID: "ev", MarcadaPor: "ia", ChaveIdempotencia: chave,
		Inicio: pgtype.Timestamptz{Time: inicio, Valid: true}, Fim: pgtype.Timestamptz{Time: inicio.Add(time.Hour), Valid: true}})
}

func novaChave(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var u pgtype.UUID
	if err := pool.QueryRow(t.Context(), "SELECT uuidv7()").Scan(&u); err != nil {
		t.Fatal(err)
	}
	return u
}

func TestAgenda_TenantNaoLeOutro(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	if err := q.ConectarAgenda(t.Context(), db.ConectarAgendaParams{TenantID: a.tenant, TokenCifrado: []byte("x"), ConectadaPor: a.admin}); err != nil {
		t.Fatal(err)
	}
	r, err := a.marcar(t, q, novaChave(t, pool))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := q.BuscarAgenda(t.Context(), b.tenant); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B lendo agenda = %v, quero ErrNoRows", err)
	}
	if _, err := q.BuscarReuniao(t.Context(), db.BuscarReuniaoParams{TenantID: b.tenant, ID: r.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B lendo reunião de A = %v, quero ErrNoRows", err)
	}
	if _, err := q.BuscarReuniaoPorChave(t.Context(), db.BuscarReuniaoPorChaveParams{TenantID: b.tenant, ChaveIdempotencia: r.ChaveIdempotencia}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B lendo pela chave de A = %v, quero ErrNoRows", err)
	}
	if l, err := q.ListarReunioesDaConversa(t.Context(), db.ListarReunioesDaConversaParams{TenantID: b.tenant, ConversaID: a.conversa}); err != nil || len(l) != 0 {
		t.Errorf("B listando conversa de A = %d, %v; quero 0", len(l), err)
	}
	if _, err := q.DesmarcarReuniao(t.Context(), db.DesmarcarReuniaoParams{TenantID: b.tenant, ID: r.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B desmarcando reunião de A = %v, quero ErrNoRows", err)
	}
	if n, err := q.EscolherCalendario(t.Context(), db.EscolherCalendarioParams{TenantID: b.tenant, CalendarioID: "c"}); n != 0 || err != nil {
		t.Errorf("B escolhendo calendário = %d, %v; quero 0", n, err)
	}
	if ag, err := q.BuscarAgenda(t.Context(), a.tenant); err != nil || ag.CalendarioID != "primary" {
		t.Errorf("agenda de A = %+v, %v; quero intacta no principal", ag, err)
	}
}

func TestReuniao_MesmaChaveUmaSoEUmaMarcadaPorConversa(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	chave := novaChave(t, pool)
	if _, err := e.marcar(t, q, chave); err != nil {
		t.Fatal(err)
	}
	if _, err := e.marcar(t, q, chave); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("mesma chave = %v, quero ErrNoRows", err)
	}
	var pgErr *pgconn.PgError
	if _, err := e.marcar(t, q, novaChave(t, pool)); !errors.As(err, &pgErr) || pgErr.ConstraintName != "uq_reunioes_tenant_id_conversa_id_marcada" {
		t.Errorf("segunda marcada na conversa = %v, quero violação do único parcial", err)
	}
}
