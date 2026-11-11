package conhecimento

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 029, cenários 3 e 5: o agente criado tem o próprio material, o duplicar copia, e o arquivado não muda mais.
func TestFontesDoAgenteCriado(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	doc := b.indexada(t, b.a, "Rescisão", tipoDocumento, "Rescisão: traga a carteira de trabalho.")
	var de, para pgtype.UUID
	err := b.pool.QueryRow(ctx, `INSERT INTO agentes (tenant_id, papel, nome, assunto, exemplos)
		VALUES ($1, 'criado', 'Trabalhista', 'a', '{a,b,c}') RETURNING id`, tenant).Scan(&de)
	if err != nil {
		t.Fatal(err)
	}
	err = b.pool.QueryRow(ctx, `INSERT INTO agentes (tenant_id, papel, nome, assunto, exemplos)
		VALUES ($1, 'criado', 'Cópia', 'a', '{a,b,c}') RETURNING id`, tenant).Scan(&para)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, de.String(), []pgtype.UUID{doc}); err != nil {
		t.Fatal(err)
	}
	tx, err := b.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := CopiarFontesDoAgente(ctx, tx, tenant, de, para); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if ids, err := b.s.FontesDoAgente(ctx, tenant, para.String()); err != nil || len(ids) != 1 || ids[0] != doc {
		t.Fatalf("fontes da cópia = %v %v", ids, err)
	}
	if _, err := b.pool.Exec(ctx, "UPDATE agentes SET arquivado_em = now() WHERE id = $1", de); err != nil {
		t.Fatal(err)
	}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, de.String(), nil); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("mudou o material do arquivado: %v", err)
	}
	if _, err := b.s.FontesDoAgente(ctx, b.b.TenantID, para.String()); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("B leu o material do criado do A: %v", err)
	}
}
