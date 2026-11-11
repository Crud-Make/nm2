package contato

import (
	"bytes"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/contato/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 026, cenários 11, 23 e 29a: CPF só como HMAC, busca pelo CPF e pelo nome completo, sempre dentro do escritório.

func tenantDeTeste(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func contatoDeTeste(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		VALUES ($1, 'whatsapp', uuidv7()::text, $2) RETURNING id`, tenant, nome).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestCpf_GravaSoOHashEAchaSoNoEscritorio(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := tenantDeTeste(t, pool), tenantDeTeste(t, pool)
	maria := contatoDeTeste(t, pool, a, "Maria")
	hash := bytes.Repeat([]byte{7}, 32)

	final, err := q.DefinirCpf(t.Context(), db.DefinirCpfParams{TenantID: a, ID: maria, CpfHash: hash, CpfFinal: pgtype.Text{String: "09", Valid: true}})
	if err != nil || final.String != "09" {
		t.Fatalf("gravar CPF: %v, %v", final, err)
	}
	if _, err := q.DefinirCpf(t.Context(), db.DefinirCpfParams{TenantID: b, ID: maria, CpfHash: hash, CpfFinal: pgtype.Text{String: "09", Valid: true}}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B gravou CPF em contato do A: %v", err)
	}
	if _, err := q.DefinirCpf(t.Context(), db.DefinirCpfParams{TenantID: a, ID: maria, CpfHash: []byte{1}, CpfFinal: pgtype.Text{String: "09", Valid: true}}); err == nil {
		t.Fatal("hash fora de 32 bytes devia ser recusado")
	}

	ids, err := q.ContatosPeloCpf(t.Context(), db.ContatosPeloCpfParams{TenantID: a, CpfHash: hash})
	if err != nil || len(ids) != 1 || ids[0] != maria {
		t.Fatalf("contato pelo CPF: %v, %v", ids, err)
	}
	if ids, err := q.ContatosPeloCpf(t.Context(), db.ContatosPeloCpfParams{TenantID: b, CpfHash: hash}); err != nil || len(ids) != 0 {
		t.Fatalf("B achou contato do A pelo CPF: %v, %v", ids, err)
	}
}

func TestContatosPeloNome_SemAcentoSemCaixaEEspacosUnicos(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := tenantDeTeste(t, pool), tenantDeTeste(t, pool)
	jose := contatoDeTeste(t, pool, a, "José  da Conceição")
	contatoDeTeste(t, pool, a, "José da Conceição Filho")
	contatoDeTeste(t, pool, b, "Jose da Conceicao")

	achar := func(tenant pgtype.UUID, nome string) []db.ContatosPeloNomeRow {
		t.Helper()
		r, err := q.ContatosPeloNome(t.Context(), db.ContatosPeloNomeParams{TenantID: tenant, Nome: nome})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := achar(a, "  JOSE DA CONCEICAO "); len(r) != 1 || r[0].ID != jose {
		t.Fatalf("nome completo igual devia achar só o José: %+v", r)
	}
	if r := achar(a, "José"); len(r) != 0 {
		t.Fatalf("nome parcial não bate: %+v", r)
	}
	contatoDeTeste(t, pool, a, "JOSÉ DA CONCEIÇÃO")
	if r := achar(a, "jose da conceicao"); len(r) != 2 {
		t.Fatalf("homônimos voltam os dois: %+v", r)
	}
	if r := achar(a, "   "); len(r) != 0 {
		t.Fatalf("nome vazio não bate com ninguém: %+v", r)
	}
}

// Confirmar com o CPF A e trocar para B: a conversa volta a não confirmada; regravar o mesmo CPF não mexe nela.
func TestDefinirCPF_TrocaDerrubaConfirmacaoDaConversa(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx, k := t.Context(), chaveDeTeste(t)
	a, b := tenantDeTeste(t, pool), tenantDeTeste(t, pool)
	maria, outro := contatoDeTeste(t, pool, a, "Maria"), contatoDeTeste(t, pool, b, "Outro")
	daMaria, deFora := conversaConfirmada(t, pool, a, maria), conversaConfirmada(t, pool, b, outro)
	definir := func(cpf string) {
		t.Helper()
		if _, err := DefinirCPF(ctx, pool, k, a, maria, cpf); err != nil {
			t.Fatal(err)
		}
	}
	definir(cpfDeTeste)
	confirmar(t, pool, daMaria)
	definir(cpfDeTeste)
	if !confirmada(t, pool, daMaria) {
		t.Error("regravar o mesmo CPF derrubou a confirmação")
	}
	definir(outroCPFOK)
	if confirmada(t, pool, daMaria) {
		t.Error("CPF trocado manteve a confirmação, as tentativas ou o bloqueio do CPF antigo")
	}
	if !confirmada(t, pool, deFora) {
		t.Error("CPF trocado em A mexeu na conversa de B")
	}
}

func conversaConfirmada(t *testing.T, pool *pgxpool.Pool, tenant, contato pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := pool.QueryRow(t.Context(), `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
		VALUES ($1, $2, 'whatsapp', now()) RETURNING id`, tenant, contato).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	confirmar(t, pool, id)
	return id
}

// confirmar põe as três colunas do CPF preenchidas, para ver a troca zerar cada uma.
func confirmar(t *testing.T, pool *pgxpool.Pool, conversa pgtype.UUID) {
	t.Helper()
	_, err := pool.Exec(t.Context(), `UPDATE conversas SET cpf_confirmado_ate = now() + interval '30 days',
		tentativas_cpf = 1, cpf_bloqueado_ate = now() - interval '1 day' WHERE id = $1`, conversa)
	if err != nil {
		t.Fatal(err)
	}
}

func confirmada(t *testing.T, pool *pgxpool.Pool, conversa pgtype.UUID) bool {
	t.Helper()
	var ok bool
	err := pool.QueryRow(t.Context(), `SELECT cpf_confirmado_ate IS NOT NULL OR tentativas_cpf > 0 OR cpf_bloqueado_ate IS NOT NULL
		FROM conversas WHERE id = $1`, conversa).Scan(&ok)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}
