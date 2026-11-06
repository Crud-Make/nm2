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

// Spec 055-C contra o Postgres: isolamento de tenant nas tabelas dos campos, os CHECKs e o nome único da 0136, os
// campos em vigor numa lista e a limpeza da opção removida.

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

func TestCamposChecks(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	arv := novaArvoreCampos(t, q, e)
	base := db.CriarCampoParams{TenantID: e.tenant, Nome: "Fase", Tipo: "texto", Config: []byte(`{}`)}

	recusados := map[string]func(p *db.CriarCampoParams){
		"tipo botão (fica para a 055-E)": func(p *db.CriarCampoParams) { p.Tipo = "botao" },
		"tipo IA (fica para a 055-L)":    func(p *db.CriarCampoParams) { p.Tipo = "preenchido_ia" },
		"dois donos":                     func(p *db.CriarCampoParams) { p.EspacoID, p.ListaID = arv.espaco, arv.lista1 },
		"três donos":                     func(p *db.CriarCampoParams) { p.EspacoID, p.PastaID, p.ListaID = arv.espaco, arv.pasta, arv.lista1 },
		"config que não é objeto":        func(p *db.CriarCampoParams) { p.Config = []byte(`[]`) },
		"nome em branco":                 func(p *db.CriarCampoParams) { p.Nome = "  " },
	}
	for caso, muda := range recusados {
		p := base
		muda(&p)
		if _, err := q.CriarCampo(ctx, p); codigoPg(err) != "23514" {
			t.Errorf("%s entrou: %v", caso, err)
		}
	}
	for _, tipo := range []string{"texto", "texto_longo", "numero", "moeda", "data", "lista_suspensa", "etiquetas", "caixa",
		"email", "telefone", "url", "pessoas", "arquivos", "avaliacao", "progresso", "local", "formula", "relacao", "votacao"} {
		novoCampo(t, q, e, "Campo "+tipo, db.CriarCampoParams{Tipo: tipo, PastaID: arv.pasta})
	}
}

func TestCampoNomeUnicoPorDonoForaDaLixeira(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	arv := novaArvoreCampos(t, q, e)
	escritorio := novoCampo(t, q, e, "Valor da causa", db.CriarCampoParams{})

	if _, err := q.CriarCampo(ctx, db.CriarCampoParams{TenantID: e.tenant, Nome: "VALOR DA CAUSA", Tipo: "moeda", Config: []byte(`{}`)}); codigoPg(err) != "23505" {
		t.Fatalf("nome repetido no escritório entrou: %v", err)
	}
	// O mesmo nome em outro dono vale.
	novoCampo(t, q, e, "Valor da causa", db.CriarCampoParams{EspacoID: arv.espaco})
	novoCampo(t, q, e, "Valor da causa", db.CriarCampoParams{ListaID: arv.lista1})
	novoCampo(t, q, e, "Valor da causa", db.CriarCampoParams{ListaID: arv.lista2})

	// Na lixeira não conta: o nome volta a ficar livre, e restaurar com o nome ocupado é 23505.
	if n, err := q.ApagarCampo(ctx, db.ApagarCampoParams{TenantID: e.tenant, ID: escritorio.ID}); err != nil || n != 1 {
		t.Fatalf("apagar campo sem valores: %v %d", err, n)
	}
	novo := novoCampo(t, q, e, "valor da causa", db.CriarCampoParams{})
	if _, err := q.RestaurarCampo(ctx, db.RestaurarCampoParams{TenantID: e.tenant, ID: escritorio.ID}); codigoPg(err) != "23505" {
		t.Fatalf("restaurou com o nome ocupado: %v", err)
	}
	if _, err := q.EditarCampo(ctx, db.EditarCampoParams{TenantID: e.tenant, ID: novo.ID, Nome: pgtype.Text{String: "Valor pedido", Valid: true}}); err != nil {
		t.Fatal(err)
	}
	if r, err := q.RestaurarCampo(ctx, db.RestaurarCampoParams{TenantID: e.tenant, ID: escritorio.ID}); err != nil || r.ApagadoEm.Valid {
		t.Fatalf("restaurar: %v %+v", err, r.ApagadoEm)
	}
}

func TestApagarCampoComValoresPedeConfirmarEGuardaOsValores(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	campo := novoCampo(t, q, e, "Comarca", db.CriarCampoParams{})
	tarefa := criar(t, q, e, db.CriarTarefaParams{}).ID
	gravarValor(t, q, e, tarefa, campo.ID, `"Recife"`)

	if n, err := q.ApagarCampo(ctx, db.ApagarCampoParams{TenantID: e.tenant, ID: campo.ID}); err != nil || n != 0 {
		t.Fatalf("apagou campo com valores sem confirmar: %v %d", err, n)
	}
	if n, err := q.ApagarCampo(ctx, db.ApagarCampoParams{TenantID: e.tenant, ID: campo.ID, Confirmar: true}); err != nil || n != 1 {
		t.Fatalf("apagar confirmado: %v %d", err, n)
	}
	if cs, err := q.ListarCampos(ctx, db.ListarCamposParams{TenantID: e.tenant, Apagados: true}); err != nil || len(cs) != 1 {
		t.Fatalf("lixeira: %v %d", err, len(cs))
	}
	if _, err := q.RestaurarCampo(ctx, db.RestaurarCampoParams{TenantID: e.tenant, ID: campo.ID}); err != nil {
		t.Fatal(err)
	}
	if vs, err := q.ValoresDaTarefa(ctx, db.ValoresDaTarefaParams{TenantID: e.tenant, TarefaID: tarefa}); err != nil || len(vs) != 1 || string(vs[0].Valor) != `"Recife"` {
		t.Fatalf("o valor não voltou com o campo: %v %+v", err, vs)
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

func TestLimparOpcaoRemovidaDosValores(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	etiquetas := novoCampo(t, q, e, "Etiquetas", db.CriarCampoParams{Tipo: "etiquetas"})
	suspensa := novoCampo(t, q, e, "Fase", db.CriarCampoParams{Tipo: "lista_suspensa"})
	t1, t2, t3 := criar(t, q, e, db.CriarTarefaParams{}).ID, criar(t, q, e, db.CriarTarefaParams{}).ID, criar(t, q, e, db.CriarTarefaParams{}).ID
	gravarValor(t, q, e, t1, etiquetas.ID, `["a", "b"]`)
	gravarValor(t, q, e, t2, etiquetas.ID, `["a"]`)
	gravarValor(t, q, e, t3, etiquetas.ID, `["c"]`)
	gravarValor(t, q, e, t1, suspensa.ID, `"a"`)
	gravarValor(t, q, e, t2, suspensa.ID, `"b"`)

	rs, err := q.LimparOpcoesRemovidas(ctx, db.LimparOpcoesRemovidasParams{TenantID: e.tenant, CampoID: etiquetas.ID,
		Opcoes: []string{"a"}, AutorID: e.usuario, Fonte: "pessoa"})
	if err != nil || len(rs) != 2 {
		t.Fatalf("limpar etiquetas: %v %d", err, len(rs))
	}
	if v1, v2, v3 := valorDe(t, pool, e, t1, etiquetas.ID), valorDe(t, pool, e, t2, etiquetas.ID), valorDe(t, pool, e, t3, etiquetas.ID); v1 != `["b"]` || v2 != "" || v3 != `["c"]` {
		t.Fatalf("etiquetas depois: %q %q %q", v1, v2, v3)
	}
	if _, err := q.LimparOpcoesRemovidas(ctx, db.LimparOpcoesRemovidasParams{TenantID: e.tenant, CampoID: suspensa.ID,
		Opcoes: []string{"a"}, Fonte: "pessoa"}); err != nil {
		t.Fatal(err)
	}
	if v1, v2 := valorDe(t, pool, e, t1, suspensa.ID), valorDe(t, pool, e, t2, suspensa.ID); v1 != "" || v2 != `"b"` {
		t.Fatalf("lista suspensa depois: %q %q", v1, v2)
	}
	var linhas int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM tarefas_historico WHERE tenant_id = $1 AND campo = 'campo:' || $2::uuid
		AND ((tarefa_id = $3 AND depois = '["b"]') OR (tarefa_id = $4 AND depois IS NULL))`,
		e.tenant, etiquetas.ID, t1, t2).Scan(&linhas); err != nil || linhas != 2 {
		t.Fatalf("histórico da limpeza: %v %d", err, linhas)
	}
}
