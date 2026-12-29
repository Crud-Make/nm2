package campo

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Ajudantes dos testes dos campos; os do núcleo ficam nos _test.go de lá, que outro pacote não importa.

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

func novoEscritorio(t *testing.T, pool *pgxpool.Pool) escritorio {
	t.Helper()
	var e escritorio
	ctx := t.Context()
	if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&e.tenant); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'u' || uuidv7() || '@teste.br', 'Dra. Ana', 'admin', 'x') RETURNING id`, e.tenant).Scan(&e.usuario); err != nil {
		t.Fatal(err)
	}
	return e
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

func uuidDe(t *testing.T, s string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := id.Scan(s); err != nil {
		t.Fatalf("uuid %q: %v", s, err)
	}
	return id
}

func contarEventos(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome eventos.Nome) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2`, tenant, string(nome)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// arvoreCampos: espaço com uma pasta, a lista1 na pasta e a lista2 na raiz do espaço.
type arvoreCampos struct {
	espaco, pasta, lista1, lista2 pgtype.UUID
}

func novaArvoreCampos(t *testing.T, q *db.Queries, e escritorio) arvoreCampos {
	t.Helper()
	ctx := t.Context()
	var a arvoreCampos
	var err error
	if a.espaco, err = q.CriarEspaco(ctx, db.CriarEspacoParams{TenantID: e.tenant, Nome: "Jurídico", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	if a.pasta, err = q.CriarPasta(ctx, db.CriarPastaParams{TenantID: e.tenant, EspacoID: a.espaco, Nome: "Cível", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	if a.lista1, err = q.CriarLista(ctx, db.CriarListaParams{TenantID: e.tenant, EspacoID: a.espaco, PastaID: a.pasta, Nome: "Prazos", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	if a.lista2, err = q.CriarLista(ctx, db.CriarListaParams{TenantID: e.tenant, EspacoID: a.espaco, Nome: "Geral", Ordem: "b"}); err != nil {
		t.Fatal(err)
	}
	return a
}

func novoID() string {
	var id pgtype.UUID
	_, _ = rand.Read(id.Bytes[:])
	id.Bytes[6] = id.Bytes[6]&0x0f | 0x40
	id.Bytes[8] = id.Bytes[8]&0x3f | 0x80
	id.Valid = true
	return id.String()
}

// novoCampo cria o campo; o dono vem em p (nenhum = escritório) e o tipo padrão é texto.
func novoCampo(t *testing.T, q *db.Queries, e escritorio, nome string, p db.CriarCampoParams) db.Campo {
	t.Helper()
	p.TenantID, p.Nome = e.tenant, nome
	if p.Tipo == "" {
		p.Tipo = "texto"
	}
	if p.Config == nil {
		p.Config = []byte(`{}`)
	}
	c, err := q.CriarCampo(t.Context(), p)
	if err != nil {
		t.Fatalf("criar campo %s: %v", nome, err)
	}
	return c
}

func gravarValor(t *testing.T, q *db.Queries, e escritorio, tarefa, campo pgtype.UUID, valor string) {
	t.Helper()
	if _, err := q.GravarValorCampo(t.Context(), db.GravarValorCampoParams{TenantID: e.tenant, TarefaID: tarefa,
		CampoID: campo, Valor: []byte(valor), AtualizadoPor: e.usuario}); err != nil {
		t.Fatal(err)
	}
}

func valorDe(t *testing.T, pool *pgxpool.Pool, e escritorio, tarefa, campo pgtype.UUID) string {
	t.Helper()
	var v string
	err := pool.QueryRow(t.Context(), `SELECT valor::text FROM tarefas_campos_valores
		WHERE tenant_id = $1 AND tarefa_id = $2 AND campo_id = $3`, e.tenant, tarefa, campo).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return v
}

type clicknm struct {
	escritorio
	espaco, lista pgtype.UUID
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
	var err error
	if c.espaco, err = q.CriarEspacoPadrao(ctx, db.CriarEspacoPadraoParams{TenantID: c.tenant, Nome: "Equipe", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	if c.lista, err = q.CriarListaEntrada(ctx, db.CriarListaEntradaParams{TenantID: c.tenant, EspacoID: c.espaco, Nome: "Entrada", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	var ids []pgtype.UUID
	var nomes, cores, grupos []string
	var ordens []int32
	for _, s := range modelo(t, q, c.tenant, "Simples") {
		ids, nomes, cores = append(ids, pgtype.UUID{}), append(nomes, s.Nome), append(cores, s.Cor)
		grupos, ordens = append(grupos, s.Grupo), append(ordens, s.Ordem)
	}
	if _, err := q.GravarStatusDoDono(ctx, db.GravarStatusDoDonoParams{TenantID: c.tenant, EspacoID: c.espaco,
		Ids: ids, Nomes: nomes, Cores: cores, Grupos: grupos, Ordens: ordens}); err != nil {
		t.Fatal(err)
	}
	return c
}

func modelo(t *testing.T, q *db.Queries, tenant pgtype.UUID, nome string) []db.ListarModelosStatusRow {
	t.Helper()
	todos, err := q.ListarModelosStatus(t.Context(), tenant)
	if err != nil {
		t.Fatal(err)
	}
	var r []db.ListarModelosStatusRow
	for _, s := range todos {
		if s.ModeloNome == nome {
			r = append(r, s)
		}
	}
	return r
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

// tarefaNaEntrada cria a tarefa na lista Entrada do ClickNM pelo caso de uso.
func tarefaNaEntrada(t *testing.T, pool *pgxpool.Pool, c clicknm, n tarefa.Nova) pgtype.UUID {
	t.Helper()
	n.ListaID, n.Descricao, n.Prioridade = c.lista, "Protocolar", "media"
	tf, err := tarefa.Criar(t.Context(), pool, equipeDoPool(pool), c.quem(), n)
	if err != nil {
		t.Fatal(err)
	}
	return uuidDe(t, tf.ID)
}

// campoDoEspaco cria o campo no espaço do ClickNM (vale na Entrada).
func campoDoEspaco(t *testing.T, pool *pgxpool.Pool, c clicknm, nome, tipo, config string, obrigatorio bool) pgtype.UUID {
	t.Helper()
	return novoCampo(t, db.New(pool), c.escritorio, nome, db.CriarCampoParams{Tipo: tipo, Config: []byte(config),
		EspacoID: c.espaco, Obrigatorio: obrigatorio}).ID
}

func regraComCampo(t *testing.T, err error, campo pgtype.UUID) {
	t.Helper()
	e, ok := errors.AsType[*tarefa.ErrRegraClickNM](err)
	if !ok || e.Status != http.StatusUnprocessableEntity || e.CampoID != campo.String() {
		t.Fatalf("quero 422 com o campoId %s, veio %v", campo, err)
	}
}
