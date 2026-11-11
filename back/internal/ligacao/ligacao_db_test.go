package ligacao

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/ligacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 050, seção Dados: upload repetido não duplica, reprocessar só vira uma vez, e outro escritório não vê nem muda.

// escritorio cria tenant, usuário e contato; devolve os três ids.
func escritorio(t *testing.T, pool *pgxpool.Pool) (tenant, usuario, contato pgtype.UUID) {
	t.Helper()
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		      SELECT id, 'u' || uuidv7() || '@teste.com', 'Bia', 'atendente', 'x' FROM t RETURNING tenant_id, id),
		c AS (INSERT INTO contatos (tenant_id, canal, id_externo, nome) SELECT id, 'whatsapp', '5511', 'Ana' FROM t RETURNING id)
		SELECT u.tenant_id, u.id, c.id FROM u, c`).Scan(&tenant, &usuario, &contato)
	if err != nil {
		t.Fatal(err)
	}
	return tenant, usuario, contato
}

func nova(t *testing.T, q *db.Queries, tenant, usuario, contato pgtype.UUID, chave string) db.CriarLigacaoRow {
	t.Helper()
	l, err := q.CriarLigacao(t.Context(), db.CriarLigacaoParams{TenantID: tenant, ContatoID: contato,
		MidiaID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, EnviadoPor: usuario,
		ChaveIdempotencia: pgtype.Text{String: chave, Valid: chave != ""}})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestCriarLigacao_ChaveRepetidaDevolveAExistente(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, usuario, contato := escritorio(t, pool)
	q := db.New(pool)
	primeira := nova(t, q, tenant, usuario, contato, "k1")
	if segunda := nova(t, q, tenant, usuario, contato, "k1"); segunda.ID != primeira.ID {
		t.Fatalf("repetido criou outra ligação: %v != %v", segunda.ID, primeira.ID)
	}
}

func TestMarcarOuvindo_SoUmaVez(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, usuario, contato := escritorio(t, pool)
	q := db.New(pool)
	l := nova(t, q, tenant, usuario, contato, "")
	id := db.MarcarOuvindoParams{ID: l.ID, TenantID: tenant}
	if _, err := q.MarcarOuvindo(t.Context(), id); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("ouvindo virou ouvindo de novo: %v", err)
	}
	if _, err := q.MarcarFalhou(t.Context(), db.MarcarFalhouParams{ID: l.ID, TenantID: tenant,
		Motivo: pgtype.Text{String: "timeout", Valid: true}}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.MarcarOuvindo(t.Context(), id); err != nil {
		t.Fatalf("falhou não voltou para ouvindo: %v", err)
	}
}

func TestLigacao_OutroTenantNaoLeNemMuda(t *testing.T) {
	pool := testebanco.Pool(t)
	a, usuarioA, contatoA := escritorio(t, pool)
	b, usuarioB, contatoB := escritorio(t, pool)
	q := db.New(pool)
	l := nova(t, q, a, usuarioA, contatoA, "k1")

	_, err := q.CriarLigacao(t.Context(), db.CriarLigacaoParams{TenantID: b, ContatoID: contatoA, MidiaID: l.MidiaID,
		EnviadoPor: usuarioB, ChaveIdempotencia: pgtype.Text{String: "k2", Valid: true}})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.Code != "23503" {
		t.Fatalf("B criou ligação no contato de A: %v", err)
	}
	if outra := nova(t, q, b, usuarioB, contatoB, "k1"); outra.ID == l.ID {
		t.Fatal("B recebeu a ligação de A pela mesma chave")
	}
	if _, err := q.VerLigacao(t.Context(), db.VerLigacaoParams{ID: l.ID, TenantID: b}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B viu a ligação de A: %v", err)
	}
	lista, err := q.ListarLigacoesDoContato(t.Context(), db.ListarLigacoesDoContatoParams{TenantID: b, ContatoID: contatoA})
	if err != nil || len(lista) != 0 {
		t.Fatalf("B listou ligações do contato de A: %d, %v", len(lista), err)
	}
	if existe, _ := q.ContatoDoTenant(t.Context(), db.ContatoDoTenantParams{ContatoID: contatoA, TenantID: b}); existe {
		t.Fatal("contato de A aparece no tenant B")
	}
	if _, err := q.MarcarFalhou(t.Context(), db.MarcarFalhouParams{ID: l.ID, TenantID: b}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B mudou a ligação de A: %v", err)
	}
	if _, err := q.ApagarLigacao(t.Context(), db.ApagarLigacaoParams{ID: l.ID, TenantID: b, UsuarioID: usuarioB, Admin: true}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B apagou a ligação de A: %v", err)
	}
}
