package agente

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// O aviso do Caco sai uma vez por pessoa por dia, e escritório sem item não recebe nada.
func TestAvisarDoDia_IdempotenteESemItemSemMensagem(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	nomes := func(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) { return nil, nil }
	comItem, vazio := novoTenant(t, pool), novoTenant(t, pool)
	adv := novoUsuario(t, pool, comItem, "Adv")
	novoUsuario(t, pool, vazio, "Ninguem")
	var cliente pgtype.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO clientes (tenant_id, nome, advogado_id) VALUES ($1, 'X', $2) RETURNING id`,
		comItem, adv).Scan(&cliente); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO pendencias_cliente (tenant_id, cliente_id, tipo, criado_em)
		VALUES ($1, $2, 'documento', now() - interval '10 days')`, comItem, cliente); err != nil {
		t.Fatal(err)
	}
	terca := time.Date(2026, 12, 15, 12, 0, 0, 0, fusoSP)
	for range 2 {
		if err := AvisarDoDia(ctx, pool, nomes, terca); err != nil {
			t.Fatal(err)
		}
	}
	contar := func(sql string, tenant pgtype.UUID) (n int) {
		if err := pool.QueryRow(ctx, sql, tenant).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const msgs = `SELECT count(*) FROM chat_mensagens WHERE tenant_id = $1`
	const avisos = `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'aviso_caco'`
	if m, a := contar(msgs, comItem), contar(avisos, comItem); m != 1 || a != 1 {
		t.Fatalf("com item: %d mensagens e %d avisos, quer 1 e 1", m, a)
	}
	if m, a := contar(msgs, vazio), contar(avisos, vazio); m != 0 || a != 0 {
		t.Fatalf("sem item: %d mensagens e %d avisos, quer 0", m, a)
	}
}
