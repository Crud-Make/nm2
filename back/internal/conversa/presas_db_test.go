package conversa

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// presa grava uma mensagem de saída criada há `idade`, no estado dado.
func (e escritorio) presa(t *testing.T, conversa pgtype.UUID, status string, idade time.Duration) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := e.pool.QueryRow(t.Context(), `INSERT INTO mensagens (tenant_id, conversa_id, canal, direcao, tipo, conteudo, status, enviada_em, criada_em)
		VALUES ($1, $2, 'whatsapp', 'saida', 'text', '{}', $3, now(), now() - $4::interval) RETURNING id`,
		e.tenant, conversa, status, idade.String()).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (e escritorio) situacao(t *testing.T, id pgtype.UUID) (status, motivo string) {
	t.Helper()
	var m *string
	if err := e.pool.QueryRow(t.Context(), `SELECT status, erro_motivo FROM mensagens WHERE tenant_id = $1 AND id = $2`,
		e.tenant, id).Scan(&status, &m); err != nil {
		t.Fatal(err)
	}
	if m != nil {
		motivo = *m
	}
	return status, motivo
}

func TestFalharPresas_SoEnviandoComMaisDeCincoMinutos(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	a.receber(t, "whatsapp", "551180", "p1", base)
	b.receber(t, "whatsapp", "551181", "p2", base)
	ca, cb := a.todas(t, Filtro{})[0].ID, b.todas(t, Filtro{})[0].ID

	velha := a.presa(t, ca, "enviando", 6*time.Minute)
	nova := a.presa(t, ca, "enviando", 4*time.Minute)
	enviada := a.presa(t, ca, "enviada", 10*time.Minute)
	deB := b.presa(t, cb, "enviando", 7*time.Minute)

	if _, err := FalharPresas(t.Context(), pool, time.Now()); err != nil {
		t.Fatal(err)
	}
	if st, motivo := a.situacao(t, velha); st != "falhou" || motivo != presaMotivo {
		t.Errorf("velha: %q, %q; quero falhou com o motivo da spec", st, motivo)
	}
	if st, _ := b.situacao(t, deB); st != "falhou" {
		t.Errorf("a presa do outro escritório também vira falha, ficou %q", st)
	}
	if st, motivo := a.situacao(t, nova); st != "enviando" || motivo != "" {
		t.Errorf("nova (4 min): %q, %q; quero enviando", st, motivo)
	}
	if st, _ := a.situacao(t, enviada); st != "enviada" {
		t.Errorf("já enviada mudou para %q", st)
	}
	// Repetir não muda nada nem reenvia: o que já falhou não é tocado.
	if n, err := FalharPresas(t.Context(), pool, time.Now().Add(-time.Hour)); err != nil || n != 0 {
		t.Errorf("rodada com relógio atrasado marcou %d (%v), quero 0", n, err)
	}
}
