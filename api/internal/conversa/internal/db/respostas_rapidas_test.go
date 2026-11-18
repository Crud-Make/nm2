package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// Spec 059: um escritório não lê nem altera as respostas do outro; a pessoal só o dono; atalho único (regras 9 a 14).

func usuarioDe(t *testing.T, tx pgx.Tx, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := tx.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Ana', 'atendente', 'x') RETURNING id`, tenant).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func tenantNovo(t *testing.T, tx pgx.Tx) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := tx.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('respostas') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func texto(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func TestRespostasRapidasIsolamento(t *testing.T) {
	tx, q := preparar(t)
	ctx := t.Context()
	a, b := tenantNovo(t, tx), tenantNovo(t, tx)
	ana, beto, outro := usuarioDe(t, tx, a), usuarioDe(t, tx, a), usuarioDe(t, tx, b)
	criar := func(p db.CriarRespostaRapidaParams) db.RespostasRapida {
		t.Helper()
		r, err := q.CriarRespostaRapida(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	pessoal := criar(db.CriarRespostaRapidaParams{TenantID: a, DonoID: ana, Titulo: "Documentos", Texto: "RG e CPF",
		Atalho: texto("docs"), CriadaPor: ana})
	comp := criar(db.CriarRespostaRapidaParams{TenantID: a, Titulo: "Endereço", Texto: "Rua X", Atalho: texto("end"),
		CriadaPor: ana})

	listar := func(tenant, usuario pgtype.UUID, busca string) int {
		t.Helper()
		l, err := q.ListarRespostasRapidas(ctx, db.ListarRespostasRapidasParams{TenantID: tenant, UsuarioID: usuario, Busca: busca})
		if err != nil {
			t.Fatal(err)
		}
		return len(l)
	}
	for _, c := range []struct {
		onde         string
		tenant, quem pgtype.UUID
		busca        string
		quer         int
	}{
		{"dono vê as duas", a, ana, "", 2},
		{"colega só a compartilhada", a, beto, "", 1},
		{"agente só a compartilhada", a, pgtype.UUID{}, "", 1},
		{"outro escritório nada", b, outro, "", 0},
		{"busca sem caixa no atalho", a, ana, "DOC", 1},
		{"busca no título", a, ana, "ndere", 1},
		{"% não é curinga", a, ana, "%", 0},
	} {
		if got := listar(c.tenant, c.quem, c.busca); got != c.quer {
			t.Errorf("%s: veio %d, queria %d", c.onde, got, c.quer)
		}
	}

	if _, err := q.RespostaRapida(ctx, db.RespostaRapidaParams{TenantID: b, ID: comp.ID, UsuarioID: outro}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("outro escritório leu: %v", err)
	}
	if _, err := q.RespostaRapida(ctx, db.RespostaRapidaParams{TenantID: a, ID: pessoal.ID, UsuarioID: beto}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("colega leu a pessoal: %v", err)
	}

	editar := func(tenant, id, quem pgtype.UUID, gestor bool) error {
		_, err := q.EditarRespostaRapida(ctx, db.EditarRespostaRapidaParams{TenantID: tenant, ID: id, UsuarioID: quem,
			Gestor: gestor, Titulo: texto("Novo")})
		return err
	}
	for _, c := range []struct {
		onde             string
		tenant, id, quem pgtype.UUID
		gestor           bool
	}{
		{"outro escritório", b, comp.ID, outro, true},
		{"colega na pessoal", a, pessoal.ID, beto, true},
		{"atendente na compartilhada", a, comp.ID, beto, false},
	} {
		if err := editar(c.tenant, c.id, c.quem, c.gestor); !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("editar, %s: %v", c.onde, err)
		}
		n, err := q.ApagarRespostaRapida(ctx, db.ApagarRespostaRapidaParams{TenantID: c.tenant, ID: c.id, UsuarioID: c.quem,
			Gestor: c.gestor})
		if err != nil || n != 0 {
			t.Errorf("apagar, %s: %d linhas, %v", c.onde, n, err)
		}
	}
	if err := editar(a, comp.ID, beto, true); err != nil {
		t.Errorf("gestor na compartilhada: %v", err)
	}
	if err := editar(a, pessoal.ID, ana, false); err != nil {
		t.Errorf("dono na pessoal: %v", err)
	}
}

func TestRespostasRapidasAtalhoEChave(t *testing.T) {
	tx, _ := preparar(t)
	ctx := t.Context()
	a := tenantNovo(t, tx)
	ana, beto := usuarioDe(t, tx, a), usuarioDe(t, tx, a)
	chave := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}

	criar := func(dono pgtype.UUID, atalho string, ch pgtype.UUID) (db.RespostasRapida, error) {
		sp, err := tx.Begin(ctx) // savepoint: a violação não aborta a transação do teste
		if err != nil {
			t.Fatal(err)
		}
		r, err := db.New(sp).CriarRespostaRapida(ctx, db.CriarRespostaRapidaParams{TenantID: a, DonoID: dono,
			Titulo: "T", Texto: "X", Atalho: texto(atalho), ChaveIdempotencia: ch, CriadaPor: ana})
		if err != nil {
			_ = sp.Rollback(ctx)
			return r, err
		}
		return r, sp.Commit(ctx)
	}
	restricao := func(err error) string {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			return pg.ConstraintName
		}
		return ""
	}

	primeira, err := criar(pgtype.UUID{}, "end", chave)
	if err != nil {
		t.Fatal(err)
	}
	if deNovo, err := criar(pgtype.UUID{}, "end", chave); err != nil || deNovo.ID != primeira.ID {
		t.Errorf("mesma chave: %v, id %v", err, deNovo.ID)
	}
	if _, err := criar(pgtype.UUID{}, "END", pgtype.UUID{}); restricao(err) != "uq_respostas_rapidas_atalho_compartilhada" {
		t.Errorf("compartilhada repetida: %v", err)
	}
	if _, err := criar(ana, "end", pgtype.UUID{}); err != nil {
		t.Errorf("pessoal com o atalho de uma compartilhada: %v", err)
	}
	if _, err := criar(ana, "End", pgtype.UUID{}); restricao(err) != "uq_respostas_rapidas_atalho_pessoal" {
		t.Errorf("pessoal repetida: %v", err)
	}
	if _, err := criar(beto, "end", pgtype.UUID{}); err != nil {
		t.Errorf("o mesmo atalho de outro dono: %v", err)
	}
}
