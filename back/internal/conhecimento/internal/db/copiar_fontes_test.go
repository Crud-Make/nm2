package db_test

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 029, cenário 5: a cópia consulta o mesmo material da origem; nada cruza o tenant.
func TestCopiarFontesDoAgente(t *testing.T) {
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	q := db.New(tx)
	a, b := novoEscritorio(t, tx), novoEscritorio(t, tx)
	f1, f2 := fontePronta(t, q, a, "Honorários"), fontePronta(t, q, a, "Prazos")
	var copia pgtype.UUID
	if err := tx.QueryRow(t.Context(), `INSERT INTO agentes (tenant_id, papel, nome, assunto, exemplos)
		VALUES ($1, 'criado', 'Cópia', 'x', '{a,b,c}') RETURNING id`, a.tenant).Scan(&copia); err != nil {
		t.Fatal(err)
	}

	if n, err := q.CopiarFontesDoAgente(t.Context(), db.CopiarFontesDoAgenteParams{TenantID: b.tenant, De: a.agente, Para: b.agente}); err != nil || n != 0 {
		t.Fatalf("B não copia o material do agente do A: %d %v", n, err)
	}
	if n, err := q.CopiarFontesDoAgente(t.Context(), db.CopiarFontesDoAgenteParams{TenantID: a.tenant, De: a.agente, Para: copia}); err != nil || n != 2 {
		t.Fatalf("copia as duas fontes: %d %v", n, err)
	}
	ids, err := q.LerFontesAgente(t.Context(), db.LerFontesAgenteParams{TenantID: a.tenant, AgenteID: copia})
	if err != nil || !slices.Equal(ids, []pgtype.UUID{f1.ID, f2.ID}) {
		t.Fatalf("a cópia consulta o mesmo material: %v %v", ids, err)
	}
}
