package processo

import (
	"errors"
	"net/url"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Spec 031, cenário 36: a pasta do cliente lista no servidor os processos dos contatos ligados a ela.

func pastaComContato(t *testing.T, pool *pgxpool.Pool, tenant, contato pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Pasta') RETURNING id`,
		tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id)
		VALUES ($1, $2, $3)`, tenant, id, contato); err != nil {
		t.Fatal(err)
	}
	return id
}

func processoDoContato(t *testing.T, pool *pgxpool.Pool, e escritorioDeTeste, contato pgtype.UUID) pgtype.UUID {
	t.Helper()
	id, err := db.New(pool).CadastrarProcesso(t.Context(), db.CadastrarProcessoParams{
		TenantID: e.tenant, NumeroCnj: cnjAleatorio(t), Situacao: "ativo", CriadoPor: e.usuario, ContatoID: contato,
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestListarProcessos_FiltroClienteTrazSoOsDosContatosDaPasta(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorioDeTeste(t, pool), novoEscritorioDeTeste(t, pool)
	contatoA := contatoDeTeste(t, pool, a.tenant, "Maria")
	pasta := pastaComContato(t, pool, a.tenant, contatoA)
	doCliente := processoDoContato(t, pool, a, contatoA)
	processoDoContato(t, pool, a, contatoDeTeste(t, pool, a.tenant, "Outro")) // contato fora da pasta

	pg, err := ListarProcessos(t.Context(), pool, a.tenant, Filtro{ClienteID: pasta})
	if err != nil {
		t.Fatal(err)
	}
	if len(pg.Itens) != 1 || pg.Itens[0].ID != doCliente {
		t.Fatalf("a pasta devia trazer só o processo do contato ligado: %+v", pg.Itens)
	}
	// Tenant B com o id da pasta de A não vê nada: o filtro respeita o tenant da sessão.
	pg, err = ListarProcessos(t.Context(), pool, b.tenant, Filtro{ClienteID: pasta})
	if err != nil {
		t.Fatal(err)
	}
	if len(pg.Itens) != 0 {
		t.Fatalf("B não pode ver processos da pasta de A: %+v", pg.Itens)
	}
}

func TestFiltroDaURL_Cliente(t *testing.T) {
	f, err := filtroDaURL(url.Values{"cliente": {"0195f0a0-0000-7000-8000-000000000001"}})
	if err != nil || !f.ClienteID.Valid {
		t.Fatalf("cliente válido devia virar filtro: %+v, %v", f, err)
	}
	if _, err := filtroDaURL(url.Values{"cliente": {"nao-e-uuid"}}); !errors.Is(err, errFiltroInvalido) {
		t.Fatalf("cliente inválido devia dar 400: %v", err)
	}
}
