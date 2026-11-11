package controladoria

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

func TestLerQualificacao_TenantANaoLeB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	doA := criar(t, q, a, "Ana", "")
	if _, err := pool.Exec(t.Context(), `UPDATE clientes SET rg = '12.345', profissao = 'agricultora' WHERE id = $1`, doA.ID); err != nil {
		t.Fatal(err)
	}
	doB := criar(t, q, b, "Bruno", "")

	got, err := LerQualificacao(t.Context(), pool, a, doA.ID)
	if err != nil || got.Nome != "Ana" || got.Rg != "12.345" || got.Profissao != "agricultora" || got.Cep != "" {
		t.Fatalf("LerQualificacao(A) = %+v, %v", got, err)
	}
	if _, err := LerQualificacao(t.Context(), pool, a, doB.ID); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("tenant A leu a pasta do B: %v", err)
	}
	if _, err := LerQualificacao(t.Context(), pool, a, pgtype.UUID{Bytes: [16]byte{1}, Valid: true}); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("pasta inexistente: %v", err)
	}
}
