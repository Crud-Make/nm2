package db_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// Spec 028, cenário 5: o job lê o retorno em qualquer estado, só do próprio tenant.
func TestVerRetornoPorID(t *testing.T) {
	tx, q, a, b := preparar(t)
	conversa, _ := gatilho(t, tx, a)
	r, err := agendar(t, q, a, conversa, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.CancelarRetorno(t.Context(), db.CancelarRetornoParams{TenantID: a, ConversaID: conversa, Motivo: "x"}); err != nil {
		t.Fatal(err)
	}
	if lido, err := q.VerRetorno(t.Context(), db.VerRetornoParams{TenantID: a, ID: r.ID}); err != nil || !lido.CanceladoEm.Valid {
		t.Fatalf("cancelado continua legível pelo id: %+v %v", lido, err)
	}
	if _, err := q.VerRetorno(t.Context(), db.VerRetornoParams{TenantID: b, ID: r.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B lê o retorno do A: %v", err)
	}
}

// Um turno por retorno: a retentativa retoma o aberto, fechado não abre outro; o retorno do A não serve ao B.
func TestTurnoDoRetornoUmPorRetorno(t *testing.T) {
	tx, q, a, b := preparar(t)
	conversa, _ := gatilho(t, tx, a)
	r, err := agendar(t, q, a, conversa, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	p := db.AbrirTurnoDoRetornoParams{TenantID: a, ConversaID: conversa, RetornoID: r.ID}
	turno, err := q.AbrirTurnoDoRetorno(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	if retomado, err := q.AbrirTurnoDoRetorno(t.Context(), p); err != nil || retomado != turno {
		t.Fatalf("turno aberto do mesmo retorno é retomado: %v %v", retomado, err)
	}
	if fechar(t, q, a, turno) != 1 {
		t.Fatal("o turno do retorno fecha")
	}
	if _, err := q.AbrirTurnoDoRetorno(t.Context(), p); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("retorno com turno fechado não abre outro: %v", err)
	}
	p.TenantID = b
	if _, err := q.AbrirTurnoDoRetorno(t.Context(), p); err == nil {
		t.Fatal("B abre turno com o retorno do A")
	}
}
