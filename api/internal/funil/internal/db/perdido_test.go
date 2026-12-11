package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 061 ("Dados"): marcar, reabrir e listar perdidos isolados por tenant; os CHECKs barram perda sem motivo e
// "outro" sem texto; o perdido sai do quadro e dos totais.

type escritorio struct {
	tenant, usuario pgtype.UUID
}

func linha(t *testing.T, tx pgx.Tx, sql string, args ...any) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := tx.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func preparar(t *testing.T) (pgx.Tx, *db.Queries, escritorio, escritorio) {
	t.Helper()
	tx, err := testebanco.Pool(t).Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	novo := func() escritorio {
		e := escritorio{tenant: linha(t, tx, `INSERT INTO tenants (nome) VALUES ('funil') RETURNING id`)}
		e.usuario = linha(t, tx, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			VALUES ($1, uuidv7()::text || '@teste.local', 'Ana', 'atendente', 'x') RETURNING id`, e.tenant)
		if _, err := tx.Exec(t.Context(), `SELECT semear_etapas_funil($1)`, e.tenant); err != nil {
			t.Fatal(err)
		}
		return e
	}
	return tx, db.New(tx), novo(), novo()
}

// lead grava um contato triado como lead na etapa da chave.
func lead(t *testing.T, tx pgx.Tx, e escritorio, nome, chave string) pgtype.UUID {
	t.Helper()
	c := linha(t, tx, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, $2)
		RETURNING id`, e.tenant, nome)
	linha(t, tx, `INSERT INTO contatos_funil (tenant_id, contato_id, triagem, etapa_id, etapa_desde)
		SELECT $1, $2, 'lead', id, now() FROM etapas_funil WHERE tenant_id = $1 AND chave = $3 RETURNING id`, e.tenant, c, chave)
	return c
}

func etapa(t *testing.T, tx pgx.Tx, e escritorio, chave string) pgtype.UUID {
	t.Helper()
	return linha(t, tx, `SELECT id FROM etapas_funil WHERE tenant_id = $1 AND chave = $2`, e.tenant, chave)
}

func marcar(t *testing.T, q *db.Queries, e escritorio, contato pgtype.UUID, motivo string, texto pgtype.Text) error {
	t.Helper()
	_, err := q.MarcarPerdido(t.Context(), db.MarcarPerdidoParams{
		PerdidoPor: e.usuario, Motivo: motivo, MotivoTexto: texto, TenantID: e.tenant, ContatoID: contato,
	})
	return err
}

func TestPerdido_MarcarSaiDoQuadroEReabreNaEtapa(t *testing.T) {
	tx, q, a, _ := preparar(t)
	maria := lead(t, tx, a, "Maria", "qualificacao")
	lead(t, tx, a, "João", "qualificacao")
	qual := etapa(t, tx, a, "qualificacao")
	if err := marcar(t, q, a, maria, "preco", pgtype.Text{}); err != nil {
		t.Fatal(err)
	}
	if err := marcar(t, q, a, maria, "momento", pgtype.Text{}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("marcar duas vezes = %v, quero 0 linhas", err)
	}
	cartoes, err := q.ListarCartoes(t.Context(), db.ListarCartoesParams{TenantID: a.tenant})
	if err != nil || len(cartoes) != 1 || cartoes[0].ContatoID == maria {
		t.Fatalf("quadro com perdido: %+v %v", cartoes, err)
	}
	totais, err := q.ContarPorEtapa(t.Context(), a.tenant)
	if err != nil || len(totais) != 1 || totais[0].Total != 1 {
		t.Fatalf("totais com perdido: %+v %v", totais, err)
	}
	if _, err := q.MoverEtapa(t.Context(), db.MoverEtapaParams{Para: qual, TenantID: a.tenant, ContatoID: maria, De: qual}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("mover perdido = %v, quero 0 linhas", err)
	}
	perdidos, err := q.ListarPerdidos(t.Context(), db.ListarPerdidosParams{TenantID: a.tenant, Busca: "mar"})
	if err != nil || len(perdidos) != 1 || perdidos[0].ContatoID != maria || perdidos[0].MotivoPerda.String != "preco" || perdidos[0].EtapaID != qual {
		t.Fatalf("coluna Perdido: %+v %v", perdidos, err)
	}
	volta, err := q.ReabrirLead(t.Context(), db.ReabrirLeadParams{Para: qual, TenantID: a.tenant, ContatoID: maria})
	if err != nil || volta.EtapaID != qual {
		t.Fatalf("reabrir: %+v %v", volta, err)
	}
	if _, err := q.ReabrirLead(t.Context(), db.ReabrirLeadParams{Para: qual, TenantID: a.tenant, ContatoID: maria}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("reabrir quem não está perdido = %v, quero 0 linhas", err)
	}
	if n, _ := q.ContarPorEtapa(t.Context(), a.tenant); n[0].Total != 2 {
		t.Fatalf("reaberto não voltou aos totais: %+v", n)
	}
}

func TestPerdido_IsoladoPorTenant(t *testing.T) {
	tx, q, a, b := preparar(t)
	doB := lead(t, tx, b, "Do B", "lead_novo")
	if err := marcar(t, q, a, doB, "preco", pgtype.Text{}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A marca o lead do B: %v", err)
	}
	if err := marcar(t, q, b, doB, "preco", pgtype.Text{}); err != nil {
		t.Fatal(err)
	}
	if p, err := q.ListarPerdidos(t.Context(), db.ListarPerdidosParams{TenantID: a.tenant}); err != nil || len(p) != 0 {
		t.Fatalf("A lista o perdido do B: %+v %v", p, err)
	}
	_, err := q.ReabrirLead(t.Context(), db.ReabrirLeadParams{Para: etapa(t, tx, a, "lead_novo"), TenantID: a.tenant, ContatoID: doB})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A reabre o lead do B: %v", err)
	}
}

func TestPerdido_ChecksRecusam(t *testing.T) {
	tx, q, a, _ := preparar(t)
	c := lead(t, tx, a, "Maria", "lead_novo")
	casos := map[string]func() error{
		"outro sem texto": func() error { return marcar(t, q, a, c, "outro", pgtype.Text{String: "  ", Valid: true}) },
		"fora da lista":   func() error { return marcar(t, q, a, c, "caro", pgtype.Text{}) },
		"texto sem outro": func() error { return marcar(t, q, a, c, "preco", pgtype.Text{String: "x", Valid: true}) },
		"perdido sem motivo": func() error {
			_, err := tx.Exec(t.Context(), `UPDATE contatos_funil SET perdido_em = now() WHERE tenant_id = $1 AND contato_id = $2`, a.tenant, c)
			return err
		},
	}
	for nome, f := range casos {
		sp, err := tx.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		var pg *pgconn.PgError
		if err := f(); !errors.As(err, &pg) || pg.Code != "23514" {
			t.Errorf("%s = %v, quero 23514", nome, err)
		}
		_ = sp.Rollback(t.Context())
	}
	if err := marcar(t, q, a, c, "outro", pgtype.Text{String: "mudou de cidade", Valid: true}); err != nil {
		t.Fatalf("outro com texto: %v", err)
	}
}
