package formulario

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Ajudantes dos testes dos formulários; os do núcleo ficam nos _test.go de lá, que outro pacote não importa.

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

type escritorio struct {
	tenant, usuario pgtype.UUID
}

// clicknm é um escritório com o espaço padrão, a lista Entrada e os status do modelo Simples.
type clicknm struct {
	escritorio
	espaco, lista pgtype.UUID
}

func (c clicknm) quem() sessao.Identidade {
	return sessao.Identidade{TenantID: c.tenant, UsuarioID: c.usuario, Papel: sessao.Admin}
}

func novoClickNM(t *testing.T, pool *pgxpool.Pool) clicknm {
	t.Helper()
	ctx := t.Context()
	var c clicknm
	if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&c.tenant); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'u' || uuidv7() || '@teste.br', 'Dra. Ana', 'admin', 'x') RETURNING id`, c.tenant).Scan(&c.usuario); err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	if err := q.SemearModelosStatus(ctx, c.tenant); err != nil {
		t.Fatal(err)
	}
	var err error
	if c.espaco, err = q.CriarEspacoPadrao(ctx, db.CriarEspacoPadraoParams{TenantID: c.tenant, Nome: "Equipe", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	if c.lista, err = q.CriarListaEntrada(ctx, db.CriarListaEntradaParams{TenantID: c.tenant, EspacoID: c.espaco, Nome: "Entrada", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	statusSimples(t, q, c.tenant, c.espaco)
	return c
}

// statusSimples copia o modelo Simples para o espaço.
func statusSimples(t *testing.T, q *db.Queries, tenant, espaco pgtype.UUID) {
	t.Helper()
	todos, err := q.ListarModelosStatus(t.Context(), tenant)
	if err != nil {
		t.Fatal(err)
	}
	p := db.GravarStatusDoDonoParams{TenantID: tenant, EspacoID: espaco}
	for _, s := range todos {
		if s.ModeloNome != "Simples" {
			continue
		}
		p.Ids, p.Nomes, p.Cores = append(p.Ids, pgtype.UUID{}), append(p.Nomes, s.Nome), append(p.Cores, s.Cor)
		p.Grupos, p.Ordens = append(p.Grupos, s.Grupo), append(p.Ordens, s.Ordem)
	}
	if _, err := q.GravarStatusDoDono(t.Context(), p); err != nil {
		t.Fatal(err)
	}
}

// arvoreCheia é um espaço com pasta, lista e uma tarefa com status do espaço.
type arvoreCheia struct{ espaco, pasta, lista, tarefa pgtype.UUID }

func novaArvoreCheia(t *testing.T, pool *pgxpool.Pool, c clicknm) arvoreCheia {
	t.Helper()
	ctx, q := t.Context(), db.New(pool)
	var a arvoreCheia
	var err error
	if a.espaco, err = q.CriarEspaco(ctx, db.CriarEspacoParams{TenantID: c.tenant, Nome: "Jurídico", Ordem: "b"}); err != nil {
		t.Fatal(err)
	}
	statusSimples(t, q, c.tenant, a.espaco)
	if a.pasta, err = q.CriarPasta(ctx, db.CriarPastaParams{TenantID: c.tenant, EspacoID: a.espaco, Nome: "Casos", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	if a.lista, err = q.CriarLista(ctx, db.CriarListaParams{TenantID: c.tenant, EspacoID: a.espaco, PastaID: a.pasta, Nome: "Abertos", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	a.tarefa = criar(t, q, c.escritorio, db.CriarTarefaParams{}).ID
	if _, err = pool.Exec(ctx, `UPDATE tarefas SET lista_id = $3,
		status_id = (SELECT id FROM status_tarefa WHERE tenant_id = $1 AND espaco_id = $4 ORDER BY ordem LIMIT 1)
		WHERE tenant_id = $1 AND id = $2`, c.tenant, a.tarefa, a.lista, a.espaco); err != nil {
		t.Fatal(err)
	}
	return a
}

func criar(t *testing.T, q *db.Queries, e escritorio, p db.CriarTarefaParams) db.CriarTarefaRow {
	t.Helper()
	p.TenantID = e.tenant
	if p.Descricao == "" {
		p.Descricao = "Falar com o cliente"
	}
	if p.Prioridade == "" {
		p.Prioridade = "media"
	}
	if p.Origem == "" {
		p.Origem = "pessoa"
	}
	r, err := q.CriarTarefa(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func gestorDe(e escritorio) sessao.Identidade {
	return sessao.Identidade{TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Gestor}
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

func midiaDeTeste(t *testing.T, pool *pgxpool.Pool) *midia.Modulo {
	t.Helper()
	arq, err := midia.New(pool, midia.Config{Dir: t.TempDir(), ChaveURL: []byte("chave-de-teste-da-midia-32-bytes"), URLPublica: "http://teste"})
	if err != nil {
		t.Fatal(err)
	}
	return arq
}

func campoDoEspaco(t *testing.T, pool *pgxpool.Pool, c clicknm, nome, tipo, config string, obrigatorio bool) pgtype.UUID {
	t.Helper()
	campo, err := db.New(pool).CriarCampo(t.Context(), db.CriarCampoParams{TenantID: c.tenant, Nome: nome, Tipo: tipo,
		Config: []byte(config), EspacoID: c.espaco, Obrigatorio: obrigatorio})
	if err != nil {
		t.Fatalf("criar campo %s: %v", nome, err)
	}
	return campo.ID
}

func statusPorNome(t *testing.T, pool *pgxpool.Pool, c clicknm, tipo string, id pgtype.UUID) map[string]string {
	t.Helper()
	cs, err := tarefa.VerStatus(t.Context(), pool, c.quem(), tipo, id)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	for _, s := range cs.Itens {
		m[s.Nome] = s.ID
	}
	return m
}

// esperarFonte confere que o evento da tarefa saiu uma vez, com a fonte.
func esperarFonte(t *testing.T, pool *pgxpool.Pool, c clicknm, id pgtype.UUID, nome eventos.Nome, fonte tarefa.Fonte) {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT dados FROM eventos WHERE tenant_id = $1 AND nome = $2 AND dados->>'tarefaId' = $3
		ORDER BY criado_em`, c.tenant, string(nome), id.String())
	if err != nil {
		t.Fatal(err)
	}
	ds, err := pgx.CollectRows(rows, pgx.RowTo[map[string]string])
	if err != nil {
		t.Fatal(err)
	}
	if len(ds) != 1 || ds[0]["fonte"] != string(fonte) {
		t.Fatalf("%s da tarefa devia sair uma vez com fonte %s: %v", nome, fonte, ds)
	}
}

func violou(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.ConstraintName == constraint
}
