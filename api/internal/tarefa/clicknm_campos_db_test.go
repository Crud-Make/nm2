package tarefa

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-C contra o Postgres: tenant e campos em vigor.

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

// semearB grava em B um campo do espaço acrescentado a uma lista, com valor e voto numa tarefa.
func semearB(t *testing.T, q *db.Queries, b escritorio) (arvoreCampos, db.Campo, pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	arv := novaArvoreCampos(t, q, b)
	campo := novoCampo(t, q, b, "Fase", db.CriarCampoParams{Tipo: "etiquetas", EspacoID: arv.espaco})
	tarefa := criar(t, q, b, db.CriarTarefaParams{}).ID
	gravarValor(t, q, b, tarefa, campo.ID, `["x"]`)
	if _, err := q.AdicionarCampoNaLista(ctx, db.AdicionarCampoNaListaParams{TenantID: b.tenant, CampoID: campo.ID, ListaID: arv.lista2}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Votar(ctx, db.VotarParams{TenantID: b.tenant, CampoID: campo.ID, TarefaID: tarefa, UsuarioID: b.usuario}); err != nil {
		t.Fatal(err)
	}
	return arv, campo, tarefa
}

func TestCamposTenantANaoLeOsDeB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	arvB, campoB, tarefaB := semearB(t, q, b)

	if cs, err := q.ListarCampos(ctx, db.ListarCamposParams{TenantID: a.tenant}); err != nil || len(cs) != 0 {
		t.Fatalf("A leu os campos de B: %v %d", err, len(cs))
	}
	if _, err := q.BuscarCampo(ctx, db.BuscarCampoParams{TenantID: a.tenant, ID: campoB.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A buscou o campo de B: %v", err)
	}
	if cs, err := q.CamposEmVigorDaLista(ctx, db.CamposEmVigorDaListaParams{TenantID: a.tenant, ListaID: arvB.lista2}); err != nil || len(cs) != 0 {
		t.Fatalf("A leu os campos da lista de B: %v %d", err, len(cs))
	}
	if vs, err := q.ValoresDaTarefa(ctx, db.ValoresDaTarefaParams{TenantID: a.tenant, TarefaID: tarefaB}); err != nil || len(vs) != 0 {
		t.Fatalf("A leu os valores de B: %v %d", err, len(vs))
	}
	if n, err := q.ContarValoresDoCampo(ctx, db.ContarValoresDoCampoParams{TenantID: a.tenant, CampoID: campoB.ID}); err != nil || n != 0 {
		t.Fatalf("A contou os valores de B: %v %d", err, n)
	}
	if vs, err := q.QuemVotou(ctx, db.QuemVotouParams{TenantID: a.tenant, TarefaID: tarefaB}); err != nil || len(vs) != 0 {
		t.Fatalf("A leu os votos de B: %v %d", err, len(vs))
	}
	if ts, err := q.AcessoDasTarefas(ctx, db.AcessoDasTarefasParams{TenantID: a.tenant, UsuarioID: a.usuario, Ids: []pgtype.UUID{tarefaB}}); err != nil || len(ts) != 0 {
		t.Fatalf("A viu a tarefa de B pela relação: %v %d", err, len(ts))
	}
}

func TestCamposTenantANaoMexeEmB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	arvB, campoB, tarefaB := semearB(t, q, b)
	arvA := novaArvoreCampos(t, q, a)
	tarefaA := criar(t, q, a, db.CriarTarefaParams{}).ID

	if _, err := q.EditarCampo(ctx, db.EditarCampoParams{TenantID: a.tenant, ID: campoB.ID, Nome: pgtype.Text{String: "x", Valid: true}}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A editou o campo de B: %v", err)
	}
	if n, err := q.ApagarCampo(ctx, db.ApagarCampoParams{TenantID: a.tenant, ID: campoB.ID, Confirmar: true}); err != nil || n != 0 {
		t.Fatalf("A apagou o campo de B: %v %d", err, n)
	}
	if rs, err := q.LimparOpcoesRemovidas(ctx, db.LimparOpcoesRemovidasParams{TenantID: a.tenant, CampoID: campoB.ID,
		Opcoes: []string{"x"}, Fonte: "pessoa"}); err != nil || len(rs) != 0 {
		t.Fatalf("A limpou os valores de B: %v %d", err, len(rs))
	}
	if n, err := q.ContarValoresDoCampo(ctx, db.ContarValoresDoCampoParams{TenantID: b.tenant, CampoID: campoB.ID}); err != nil || n != 1 {
		t.Fatalf("o valor de B sumiu: %v %d", err, n)
	}
	// O espaço, a lista, o campo e a tarefa de B não servem para A (FK composta).
	if _, err := q.CriarCampo(ctx, db.CriarCampoParams{TenantID: a.tenant, Nome: "x", Tipo: "texto", Config: []byte(`{}`), EspacoID: arvB.espaco}); codigoPg(err) != "23503" {
		t.Fatalf("A criou campo no espaço de B: %v", err)
	}
	if _, err := q.AdicionarCampoNaLista(ctx, db.AdicionarCampoNaListaParams{TenantID: a.tenant, CampoID: campoB.ID, ListaID: arvA.lista1}); codigoPg(err) != "23503" {
		t.Fatalf("A acrescentou o campo de B: %v", err)
	}
	if _, err := q.GravarValorCampo(ctx, db.GravarValorCampoParams{TenantID: a.tenant, TarefaID: tarefaA, CampoID: campoB.ID, Valor: []byte(`"x"`)}); codigoPg(err) != "23503" {
		t.Fatalf("A gravou valor no campo de B: %v", err)
	}
	if _, err := q.Votar(ctx, db.VotarParams{TenantID: a.tenant, CampoID: campoB.ID, TarefaID: tarefaB, UsuarioID: a.usuario}); codigoPg(err) != "23503" {
		t.Fatalf("A votou na tarefa de B: %v", err)
	}
}

func origens(t *testing.T, q *db.Queries, e escritorio, lista pgtype.UUID) map[string]string {
	t.Helper()
	cs, err := q.CamposEmVigorDaLista(t.Context(), db.CamposEmVigorDaListaParams{TenantID: e.tenant, ListaID: lista})
	if err != nil {
		t.Fatal(err)
	}
	m := make(map[string]string, len(cs))
	for _, c := range cs {
		if _, repetido := m[c.Nome]; repetido {
			t.Errorf("campo %s veio duas vezes", c.Nome)
		}
		m[c.Nome] = c.Origem
	}
	return m
}

func iguais(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func acrescentar(t *testing.T, q *db.Queries, e escritorio, campo, lista pgtype.UUID) {
	t.Helper()
	if _, err := q.AdicionarCampoNaLista(t.Context(), db.AdicionarCampoNaListaParams{TenantID: e.tenant, CampoID: campo, ListaID: lista}); err != nil {
		t.Fatal(err)
	}
}

func TestCamposEmVigorHerancaEAdicionados(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	arv := novaArvoreCampos(t, q, e)
	outra := novaArvoreCampos(t, q, e)

	doEspaco := novoCampo(t, q, e, "Do espaço", db.CriarCampoParams{EspacoID: arv.espaco})
	novoCampo(t, q, e, "Da pasta", db.CriarCampoParams{PastaID: arv.pasta})
	novoCampo(t, q, e, "Da lista1", db.CriarCampoParams{ListaID: arv.lista1})
	daLista2 := novoCampo(t, q, e, "Da lista2", db.CriarCampoParams{ListaID: arv.lista2})
	doEscritorio := novoCampo(t, q, e, "Do escritório", db.CriarCampoParams{})
	novoCampo(t, q, e, "Escritório não acrescentado", db.CriarCampoParams{})
	novoCampo(t, q, e, "De outro espaço", db.CriarCampoParams{EspacoID: outra.espaco})
	naLixeira := novoCampo(t, q, e, "Na lixeira", db.CriarCampoParams{EspacoID: arv.espaco})
	if _, err := q.ApagarCampo(t.Context(), db.ApagarCampoParams{TenantID: e.tenant, ID: naLixeira.ID}); err != nil {
		t.Fatal(err)
	}
	acrescentar(t, q, e, doEscritorio.ID, arv.lista1)
	acrescentar(t, q, e, daLista2.ID, arv.lista1) // de outro nó
	acrescentar(t, q, e, doEspaco.ID, arv.lista1) // herdado e acrescentado: fica a origem herdada

	if got, want := origens(t, q, e, arv.lista1), map[string]string{"Do espaço": "espaco", "Da pasta": "pasta",
		"Da lista1": "lista", "Do escritório": "adicionado", "Da lista2": "adicionado"}; !iguais(got, want) {
		t.Errorf("lista1: %v, queria %v", got, want)
	}
	if got, want := origens(t, q, e, arv.lista2), map[string]string{"Do espaço": "espaco", "Da lista2": "lista"}; !iguais(got, want) {
		t.Errorf("lista2 (fora da pasta): %v, queria %v", got, want)
	}
	if _, err := q.ApagarCampo(t.Context(), db.ApagarCampoParams{TenantID: e.tenant, ID: daLista2.ID}); err != nil {
		t.Fatal(err)
	}
	if got := origens(t, q, e, arv.lista1); got["Da lista2"] != "" {
		t.Errorf("campo na lixeira continua acrescentado: %v", got)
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
