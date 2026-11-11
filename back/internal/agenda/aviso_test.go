package agenda

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agenda/google"
	"github.com/Crud-Make/nm2/back/internal/agenda/internal/db"
)

// Spec 013, itens 11, 16 e 18: invalid_grant abre o aviso crítico; conectar de novo o fecha.

func (a agendaDeTeste) avisosAbertos(t *testing.T, tenant pgtype.UUID) int {
	t.Helper()
	var n int
	err := a.m.pool.QueryRow(t.Context(), `SELECT count(*) FROM avisos WHERE tenant_id = $1
		AND tipo = 'agenda_desconectada' AND status = 'aberto'`, tenant).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCentral_AgendaRevogadaAbreEConectarFecha(t *testing.T) {
	a := novaAgendaDeTeste(t)
	a.conectar(t, a.e)
	a.conectar(t, a.outro)
	revogado := google.ErrRevogado
	if err := a.m.tratar(t.Context(), a.e.tenant, revogado); !errors.Is(err, ErrNaoConectada) {
		t.Fatalf("revogado vira ErrNaoConectada, veio %v", err)
	}
	if n := a.avisosAbertos(t, a.e.tenant); n != 1 {
		t.Fatalf("agenda revogada abre 1 aviso, ficaram %d", n)
	}
	if n := a.avisosAbertos(t, a.outro.tenant); n != 0 {
		t.Errorf("aviso vazou para outro escritório: %d", n)
	}
	err := a.m.gravarConexao(t.Context(), db.ConectarAgendaParams{TenantID: a.e.tenant, TokenCifrado: []byte("x"), ConectadaPor: a.e.admin})
	if err != nil {
		t.Fatal(err)
	}
	if n := a.avisosAbertos(t, a.e.tenant); n != 0 {
		t.Errorf("conectar de novo fecha o aviso, ficaram %d", n)
	}
}
