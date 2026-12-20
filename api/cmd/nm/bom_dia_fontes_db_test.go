package main

import (
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 093: tenant vazio tem as cinco fontes sem dados e nenhuma situação zerada; com um honorário, o financeiro conta.
func TestFontesBomDia_TenantVazioSemDados(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	novo := func() pgtype.UUID {
		var id pgtype.UUID
		if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	f := fontesBomDia{pool: pool}
	vazio := novo()
	c, err := f.Contar(ctx, vazio, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Situacoes) != 0 || !slices.Equal(c.SemDados, painel.TiposBomDia) {
		t.Fatalf("tenant vazio: %+v", c)
	}
	comHonorario := novo()
	if _, err := pool.Exec(ctx, `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, 'João') RETURNING id)
		INSERT INTO honorarios (tenant_id, contato_id, descricao, valor_total_centavos, forma) SELECT $1, id, 'x', 1000, 'avista' FROM c`, comHonorario); err != nil {
		t.Fatal(err)
	}
	c, err = f.Contar(ctx, comHonorario, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(c.SemDados, painel.ValorEmAtraso) || len(c.Situacoes) != 1 || c.Situacoes[0].Tipo != painel.ValorEmAtraso {
		t.Fatalf("com honorário: %+v", c)
	}
}
