package tempo

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Cópia dos ajudantes de teste do pacote tarefa: os _test.go de lá não se importam.

type escritorio struct {
	tenant, usuario pgtype.UUID
}

func novoEscritorio(t *testing.T, pool *pgxpool.Pool) escritorio {
	t.Helper()
	var e escritorio
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&e.tenant); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'u' || uuidv7() || '@teste.br', 'Dra. Ana', 'admin', 'x') RETURNING id`, e.tenant).Scan(&e.usuario); err != nil {
		t.Fatal(err)
	}
	return e
}

func atendenteNovo(t *testing.T, pool *pgxpool.Pool, e escritorio) sessao.Identidade {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'a' || uuidv7() || '@teste.br', 'Bia', 'atendente', 'x') RETURNING id`, e.tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return sessao.Identidade{TenantID: e.tenant, UsuarioID: id, Papel: sessao.Atendente}
}

type clicknm struct {
	escritorio
	lista pgtype.UUID
}

func (c clicknm) quem() sessao.Identidade {
	return sessao.Identidade{TenantID: c.tenant, UsuarioID: c.usuario, Papel: sessao.Admin}
}

// novoClickNM faz a primeira execução: templates, espaço padrão com os status do Simples e a Entrada.
func novoClickNM(t *testing.T, pool *pgxpool.Pool) clicknm {
	t.Helper()
	ctx := t.Context()
	c := clicknm{escritorio: novoEscritorio(t, pool)}
	q := db.New(pool)
	if err := q.SemearModelosStatus(ctx, c.tenant); err != nil {
		t.Fatal(err)
	}
	espaco, err := q.CriarEspacoPadrao(ctx, db.CriarEspacoPadraoParams{TenantID: c.tenant, Nome: "Equipe", Ordem: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if c.lista, err = q.CriarListaEntrada(ctx, db.CriarListaEntradaParams{TenantID: c.tenant, EspacoID: espaco, Nome: "Entrada", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	statusSimples(t, q, c.tenant, espaco)
	return c
}

// statusSimples grava no espaço os status do template Simples e devolve o id do "A fazer".
func statusSimples(t *testing.T, q *db.Queries, tenant, espaco pgtype.UUID) pgtype.UUID {
	t.Helper()
	todos, err := q.ListarModelosStatus(t.Context(), tenant)
	if err != nil {
		t.Fatal(err)
	}
	p := db.GravarStatusDoDonoParams{TenantID: tenant, EspacoID: espaco}
	for _, s := range todos {
		if s.ModeloNome == "Simples" {
			p.Ids, p.Nomes, p.Cores = append(p.Ids, pgtype.UUID{}), append(p.Nomes, s.Nome), append(p.Cores, s.Cor)
			p.Grupos, p.Ordens = append(p.Grupos, s.Grupo), append(p.Ordens, s.Ordem)
		}
	}
	gravados, err := q.GravarStatusDoDono(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range gravados {
		if s.Nome == "A fazer" {
			return s.ID
		}
	}
	t.Fatal(`o template Simples não tem "A fazer"`)
	return pgtype.UUID{}
}

// listaPrivada cria um espaço privado (o admin do clicknm é o membro) com uma lista e devolve a lista e o "A fazer".
func listaPrivada(t *testing.T, pool *pgxpool.Pool, c clicknm) (lista, aFazer pgtype.UUID) {
	t.Helper()
	ctx, q := t.Context(), db.New(pool)
	espaco, err := q.CriarEspaco(ctx, db.CriarEspacoParams{TenantID: c.tenant, Nome: "Sócios", Privado: true, Ordem: "b", CriadoPor: c.usuario})
	if err != nil {
		t.Fatal(err)
	}
	if err := q.TrocarMembrosEspaco(ctx, db.TrocarMembrosEspacoParams{TenantID: c.tenant, EspacoID: espaco, UsuarioIds: []pgtype.UUID{c.usuario}}); err != nil {
		t.Fatal(err)
	}
	if lista, err = q.CriarLista(ctx, db.CriarListaParams{TenantID: c.tenant, EspacoID: espaco, Nome: "Sigilo", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	return lista, statusSimples(t, q, c.tenant, espaco)
}

// naEntrada cria a tarefa e a leva para a Entrada (primeiro status do grupo).
func naEntrada(t *testing.T, pool *pgxpool.Pool, c clicknm, p db.CriarTarefaParams) pgtype.UUID {
	t.Helper()
	q := db.New(pool)
	p.TenantID, p.Prioridade, p.Origem = c.tenant, "media", "pessoa"
	if p.Descricao == "" {
		p.Descricao = "Falar com o cliente"
	}
	tf, err := q.CriarTarefa(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.MoverTarefasSemListaParaEntrada(t.Context(), db.MoverTarefasSemListaParaEntradaParams{TenantID: c.tenant, ListaID: c.lista, TarefaID: tf.ID}); err != nil {
		t.Fatal(err)
	}
	return tf.ID
}

// paraLista põe a tarefa na lista e no status direto no banco (o lugar não é o assunto destes testes).
func paraLista(t *testing.T, pool *pgxpool.Pool, c clicknm, tarefaID, lista, status pgtype.UUID) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `UPDATE tarefas SET lista_id = $3, status_id = $4 WHERE tenant_id = $1 AND id = $2`,
		c.tenant, tarefaID, lista, status); err != nil {
		t.Fatal(err)
	}
}

// equipeDoPool é o Donos dos testes: o nome de cada usuário do tenant, como o usuario.Modulo.
func equipeDoPool(pool *pgxpool.Pool) tarefa.Donos {
	return tarefa.Donos{Nomes: func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		out := map[pgtype.UUID]string{}
		for _, id := range ids {
			var nome string
			if pool.QueryRow(ctx, `SELECT nome FROM usuarios WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&nome) == nil {
				out[id] = nome
			}
		}
		return out, nil
	}}
}

func uuidDe(t *testing.T, s string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := id.Scan(s); err != nil {
		t.Fatalf("uuid %q: %v", s, err)
	}
	return id
}

func ptr[T any](v T) *T { return &v }

func ehRegra(err error, status int) bool {
	e, ok := errors.AsType[*tarefa.ErrRegraClickNM](err)
	return ok && e.Status == status
}

func codigoPg(err error) string {
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pe.Code
	}
	return ""
}
