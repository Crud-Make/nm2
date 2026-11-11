package db_test

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 028: um retorno vivo por conversa, o tenant A nunca lê nem mexe no do B, e o cancelamento perde para o disparo.

func quando(d time.Duration) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: time.Now().Add(d), Valid: true}
}

func agendar(t *testing.T, q *db.Queries, tenant, conversa pgtype.UUID, d time.Duration) (db.Retorno, error) {
	t.Helper()
	return q.AgendarRetorno(t.Context(), db.AgendarRetornoParams{
		TenantID: tenant, ConversaID: conversa, Motivo: "boleto", Prometido: "te chamo segunda", ParaQuando: quando(d),
	})
}

func TestUmRetornoVivoPorConversa(t *testing.T) {
	tx, q, a, _ := preparar(t)
	conversa, _ := gatilho(t, tx, a)
	primeiro, err := agendar(t, q, a, conversa, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := agendar(t, q, a, conversa, 2*time.Hour); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("segundo vivo na mesma conversa: %v", err)
	}
	vivo, err := q.VerRetornoVivo(t.Context(), db.VerRetornoVivoParams{TenantID: a, ConversaID: conversa})
	if err != nil || vivo.ID != primeiro.ID || vivo.AgendadoPorUsuario.Valid {
		t.Fatalf("o vivo é o primeiro, agendado pelo agente: %+v %v", vivo, err)
	}
	novo := quando(3 * time.Hour)
	remarcado, err := q.RemarcarRetorno(t.Context(), db.RemarcarRetornoParams{
		TenantID: a, ConversaID: conversa, Motivo: "boleto", Prometido: "te chamo terça", ParaQuando: novo,
	})
	if err != nil || remarcado.ID != primeiro.ID || !remarcado.ParaQuando.Time.Equal(novo.Time.Truncate(time.Microsecond)) {
		t.Fatalf("remarcar muda o vivo: %+v %v", remarcado, err)
	}
	cancelado, err := q.CancelarRetorno(t.Context(), db.CancelarRetornoParams{TenantID: a, ConversaID: conversa, Motivo: "cliente pagou"})
	if err != nil || !cancelado.CanceladoEm.Valid || cancelado.MotivoCancelamento.String != "cliente pagou" {
		t.Fatalf("cancelar grava quando e por quê: %+v %v", cancelado, err)
	}
	if _, err := agendar(t, q, a, conversa, time.Hour); err != nil {
		t.Fatalf("cancelado o vivo, agenda de novo: %v", err)
	}
}

func TestRetornoIsoladoPorTenant(t *testing.T) {
	tx, q, a, b := preparar(t)
	conversa, _ := gatilho(t, tx, a)
	r, err := agendar(t, q, a, conversa, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.VerRetornoVivo(t.Context(), db.VerRetornoVivoParams{TenantID: b, ConversaID: conversa}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B lê o retorno do A: %v", err)
	}
	if _, err := q.RemarcarRetorno(t.Context(), db.RemarcarRetornoParams{
		TenantID: b, ConversaID: conversa, Motivo: "x", Prometido: "x", ParaQuando: quando(time.Hour),
	}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B remarca o do A: %v", err)
	}
	if _, err := q.CancelarRetorno(t.Context(), db.CancelarRetornoParams{TenantID: b, ConversaID: conversa, Motivo: "x"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B cancela o do A: %v", err)
	}
	if rs, err := q.CancelarRetornosDaConversa(t.Context(), db.CancelarRetornosDaConversaParams{
		TenantID: b, ConversaID: conversa, Motivo: "x",
	}); err != nil || len(rs) != 0 {
		t.Fatalf("B cancela em lote o do A: %v %v", rs, err)
	}
	if _, err := q.MarcarRetornoDisparado(t.Context(), db.MarcarRetornoDisparadoParams{TenantID: b, ID: r.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B dispara o do A: %v", err)
	}
	ids := []pgtype.UUID{conversa}
	if cs, err := q.ConversasComRetornoRecente(t.Context(), db.ConversasComRetornoRecenteParams{TenantID: b, ConversaIds: ids}); err != nil || len(cs) != 0 {
		t.Fatalf("B vê o retorno do A: %v %v", cs, err)
	}
	if cs, err := q.ConversasComRetornoRecente(t.Context(), db.ConversasComRetornoRecenteParams{TenantID: a, ConversaIds: ids}); err != nil || len(cs) != 1 {
		t.Fatalf("A vê o próprio: %v %v", cs, err)
	}
}

func TestDisparoSoDoVivoVencido(t *testing.T) {
	tx, q, a, _ := preparar(t)
	conversa, _ := gatilho(t, tx, a)
	r, err := agendar(t, q, a, conversa, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	disparar := func() error {
		_, err := q.MarcarRetornoDisparado(t.Context(), db.MarcarRetornoDisparadoParams{TenantID: a, ID: r.ID})
		return err
	}
	if err := disparar(); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("antes da hora não dispara: %v", err)
	}
	if _, err := tx.Exec(t.Context(), `UPDATE retornos SET para_quando = now() - interval '1 minute' WHERE id = $1`, r.ID); err != nil {
		t.Fatal(err)
	}
	if err := disparar(); err != nil {
		t.Fatalf("vencido dispara: %v", err)
	}
	if err := disparar(); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("dispara uma vez só: %v", err)
	}
	if _, err := q.VerRetornoVivo(t.Context(), db.VerRetornoVivoParams{TenantID: a, ConversaID: conversa}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("disparado não é vivo: %v", err)
	}
}

func TestCancelarRetornosDaConversa(t *testing.T) {
	tx, q, a, _ := preparar(t)
	conversa, _ := gatilho(t, tx, a)
	r, err := agendar(t, q, a, conversa, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	cancelar := func() []db.CancelarRetornosDaConversaRow {
		rs, err := q.CancelarRetornosDaConversa(t.Context(), db.CancelarRetornosDaConversaParams{
			TenantID: a, ConversaID: conversa, Motivo: "equipe_assumiu",
		})
		if err != nil {
			t.Fatal(err)
		}
		return rs
	}
	if rs := cancelar(); len(rs) != 1 || rs[0].ID != r.ID {
		t.Fatalf("cancela o vivo: %+v", rs)
	}
	if rs := cancelar(); len(rs) != 0 {
		t.Fatalf("sem vivo, nada a cancelar: %+v", rs)
	}
}

// Cenário 11: vivo ou disparado há menos de 24 h segura a automação; cancelado e disparado há mais não seguram.
func TestConversasComRetornoRecente(t *testing.T) {
	tx, q, a, _ := preparar(t)
	vivo, _ := gatilho(t, tx, a)
	recente, _ := gatilho(t, tx, a)
	antigo, _ := gatilho(t, tx, a)
	cancelada, _ := gatilho(t, tx, a)
	sem, _ := gatilho(t, tx, a)
	for _, c := range []pgtype.UUID{vivo, recente, antigo, cancelada} {
		if _, err := agendar(t, q, a, c, time.Hour); err != nil {
			t.Fatal(err)
		}
	}
	marcar := `UPDATE retornos SET para_quando = now() - interval '2 days', disparado_em = now() - $2::interval WHERE conversa_id = $1`
	for c, ha := range map[pgtype.UUID]string{recente: "23 hours", antigo: "25 hours"} {
		if _, err := tx.Exec(t.Context(), marcar, c, ha); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := q.CancelarRetorno(t.Context(), db.CancelarRetornoParams{TenantID: a, ConversaID: cancelada, Motivo: "x"}); err != nil {
		t.Fatal(err)
	}
	cs, err := q.ConversasComRetornoRecente(t.Context(), db.ConversasComRetornoRecenteParams{
		TenantID: a, ConversaIds: []pgtype.UUID{vivo, recente, antigo, cancelada, sem},
	})
	if err != nil || len(cs) != 2 || !slices.Contains(cs, vivo) || !slices.Contains(cs, recente) {
		t.Fatalf("seguram só o vivo e o recente: %v %v", cs, err)
	}
}

// Decisão 003: cancelar e disparar ao mesmo tempo, cada um na sua conexão; exatamente um vence, sem erro no outro.
func TestCancelarDispararAoMesmoTempo(t *testing.T) {
	pool := testebanco.Pool(t)
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a := novoTenant(t, tx)
	conversa, _ := gatilho(t, tx, a)
	r, err := agendar(t, db.New(tx), a, conversa, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	var cancelou, disparou error
	var wg sync.WaitGroup
	wg.Go(func() {
		_, cancelou = q.CancelarRetorno(t.Context(), db.CancelarRetornoParams{TenantID: a, ConversaID: conversa, Motivo: "x"})
	})
	wg.Go(func() {
		_, disparou = q.MarcarRetornoDisparado(t.Context(), db.MarcarRetornoDisparadoParams{TenantID: a, ID: r.ID})
	})
	wg.Wait()
	perdeu := func(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
	if (cancelou == nil) == (disparou == nil) || (cancelou != nil && !perdeu(cancelou)) || (disparou != nil && !perdeu(disparou)) {
		t.Fatalf("um vence e o outro não acha o vivo: cancelar=%v disparar=%v", cancelou, disparou)
	}
}
