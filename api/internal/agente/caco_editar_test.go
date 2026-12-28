package agente

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 085: o Caco corrige o telefone, o Desfazer volta o antigo; valor preenchido com fonte incerta vira pendência.
func TestCacoEditar_DesfazerVoltaValorAntigo(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	var tenant, cliente pgtype.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('t') RETURNING id`).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO clientes (tenant_id, nome, telefone) VALUES ($1, 'X', '111') RETURNING id`, tenant).Scan(&cliente); err != nil {
		t.Fatal(err)
	}
	tel := func() (s string) {
		_ = pool.QueryRow(ctx, `SELECT telefone FROM clientes WHERE id = $1`, cliente).Scan(&s)
		return
	}
	var pend pgtype.UUID
	_ = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		e, err := CacoEditar(ctx, tx, tenant, cliente, "", "telefone", "222", false)
		pend = e.Pendencia
		return err
	})
	if !pend.Valid || tel() != "111" {
		t.Fatalf("fonte incerta devia abrir pendência sem sobrescrever: pend=%v tel=%s", pend.Valid, tel())
	}
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := CacoEditar(ctx, tx, tenant, cliente, "", "telefone", "222", true)
		return err
	}); err != nil || tel() != "222" {
		t.Fatalf("edicao: err=%v tel=%s", err, tel())
	}
	as, _ := db.New(pool).ListarCacoAcoes(ctx, db.ListarCacoAcoesParams{TenantID: tenant, VePrivado: true, Limite: 10})
	if len(as) != 2 || as[0].Tipo != "editar_campo" {
		t.Fatalf("acoes: %+v", as)
	}
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		a, err := db.New(tx).DesfazerCacoAcao(ctx, db.DesfazerCacoAcaoParams{TenantID: tenant, ID: as[0].ID})
		if err != nil {
			return err
		}
		return cacoDesfazerCriado(ctx, tx, sessao.Identidade{TenantID: a.TenantID}, a)
	}); err != nil || tel() != "111" {
		t.Fatalf("desfazer: err=%v tel=%s", err, tel())
	}
}
