package tarefa

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-B contra o Postgres: isolamento de tenant nas tabelas novas, os CHECKs da 0135 e a CTE de ciclo.

func codigoPg(err error) string {
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pe.Code
	}
	return ""
}

func TestTarefaCompletaTenantANaoVeNemMexeEmB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	tarefaB := criar(t, q, b, db.CriarTarefaParams{}).ID
	if _, err := q.CriarChecklist(ctx, db.CriarChecklistParams{TenantID: b.tenant, TarefaID: tarefaB, Nome: "Peças", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.CriarComentario(ctx, db.CriarComentarioParams{TenantID: b.tenant, TarefaID: tarefaB, Texto: "oi", Mencionados: []pgtype.UUID{}}); err != nil {
		t.Fatal(err)
	}

	if cs, err := q.ChecklistsDaTarefa(ctx, db.ChecklistsDaTarefaParams{TenantID: a.tenant, TarefaID: tarefaB}); err != nil || len(cs) != 0 {
		t.Fatalf("A leu os checklists de B: %v %d", err, len(cs))
	}
	if cs, err := q.ComentariosDaTarefa(ctx, db.ComentariosDaTarefaParams{TenantID: a.tenant, TarefaID: tarefaB}); err != nil || len(cs) != 0 {
		t.Fatalf("A leu os comentários de B: %v %d", err, len(cs))
	}
	if n, err := q.ContarChecklist(ctx, db.ContarChecklistParams{TenantID: a.tenant, TarefaIds: []pgtype.UUID{tarefaB}}); err != nil || len(n) != 0 {
		t.Fatalf("A contou o checklist de B: %v %+v", err, n)
	}
	// A tarefa e o usuário de B não servem para A (FK composta).
	if _, err := q.CriarChecklist(ctx, db.CriarChecklistParams{TenantID: a.tenant, TarefaID: tarefaB, Nome: "x", Ordem: "a"}); codigoPg(err) != "23503" {
		t.Fatalf("A criou checklist na tarefa de B: %v", err)
	}
	tarefaA := criar(t, q, a, db.CriarTarefaParams{}).ID
	if err := q.TrocarResponsaveis(ctx, db.TrocarResponsaveisParams{TenantID: a.tenant, TarefaID: tarefaA, UsuarioIds: []pgtype.UUID{b.usuario}}); codigoPg(err) != "23503" {
		t.Fatalf("A pôs o usuário de B como responsável: %v", err)
	}
	if n, err := q.CriarDependencia(ctx, db.CriarDependenciaParams{TenantID: a.tenant, TarefaID: tarefaA, EsperaPorID: tarefaB}); codigoPg(err) != "23503" {
		t.Fatalf("A ficou esperando pela tarefa de B: %d %v", n, err)
	}
}

func TestTarefaCompletaChecks(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	agora := time.Now()
	ts := func(d time.Duration) pgtype.Timestamptz { return pgtype.Timestamptz{Time: agora.Add(d), Valid: true} }

	_, err := q.CriarTarefa(ctx, db.CriarTarefaParams{TenantID: e.tenant, Descricao: "x", Prioridade: "media", Origem: "pessoa",
		Inicio: ts(2 * time.Hour), Prazo: ts(time.Hour)})
	if codigoPg(err) != "23514" {
		t.Fatalf("início depois do prazo entrou: %v", err)
	}
	criar(t, q, e, db.CriarTarefaParams{Inicio: ts(time.Hour), Prazo: ts(time.Hour)}) // início = prazo vale

	tipo, err := q.CriarTipoTarefa(ctx, db.CriarTipoTarefaParams{TenantID: e.tenant, Nome: "Petição", Limite: 20})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.CriarTarefa(ctx, db.CriarTarefaParams{TenantID: e.tenant, Descricao: "x", Prioridade: "media", Origem: "pessoa",
		Tipo: pgtype.Text{String: "ligacao", Valid: true}, TipoID: tipo}); codigoPg(err) != "23514" {
		t.Fatalf("tipo_id com tipo de agenda entrou: %v", err)
	}
	criar(t, q, e, db.CriarTarefaParams{TipoID: tipo})                                    // tipo 'tarefa' (padrão) com tipo_id vale
	criar(t, q, e, db.CriarTarefaParams{Tipo: pgtype.Text{String: "marco", Valid: true}}) // tipo novo da 0135

	id := criar(t, q, e, db.CriarTarefaParams{}).ID
	if _, err := q.CriarRelacao(ctx, db.CriarRelacaoParams{TenantID: e.tenant, TarefaID: id, OutraID: id}); codigoPg(err) != "23514" {
		t.Fatalf("relação consigo mesma entrou: %v", err)
	}
	if _, err := q.CriarDependencia(ctx, db.CriarDependenciaParams{TenantID: e.tenant, TarefaID: id, EsperaPorID: id}); codigoPg(err) != "23514" {
		t.Fatalf("dependência consigo mesma entrou: %v", err)
	}
	// O par da relação é um só, em qualquer ordem (a < b).
	outra := criar(t, q, e, db.CriarTarefaParams{}).ID
	for i, esperado := range []int64{1, 0} {
		de, para := id, outra
		if i == 1 {
			de, para = outra, id
		}
		if n, err := q.CriarRelacao(ctx, db.CriarRelacaoParams{TenantID: e.tenant, TarefaID: de, OutraID: para}); err != nil || n != esperado {
			t.Fatalf("relação %d: %d linhas, esperado %d (%v)", i+1, n, esperado, err)
		}
	}
}

func TestDependenciaFariaCiclo(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	ta, tb, tc := criar(t, q, e, db.CriarTarefaParams{}).ID, criar(t, q, e, db.CriarTarefaParams{}).ID, criar(t, q, e, db.CriarTarefaParams{}).ID
	// a espera por b, b espera por c.
	for _, d := range [][2]pgtype.UUID{{ta, tb}, {tb, tc}} {
		if _, err := q.CriarDependencia(ctx, db.CriarDependenciaParams{TenantID: e.tenant, TarefaID: d[0], EsperaPorID: d[1]}); err != nil {
			t.Fatal(err)
		}
	}
	casos := []struct {
		nome           string
		tarefa, espera pgtype.UUID
		ciclo          bool
	}{
		{"c espera por a fecha o ciclo de três", tc, ta, true},
		{"c espera por b fecha o ciclo de dois", tc, tb, true},
		{"a espera por c não é ciclo", ta, tc, false},
		{"b espera por a fecha o ciclo de dois", tb, ta, true},
	}
	for _, c := range casos {
		ciclo, err := q.DependenciaFariaCiclo(ctx, db.DependenciaFariaCicloParams{TenantID: e.tenant, TarefaID: c.tarefa, EsperaPorID: c.espera})
		if err != nil || ciclo != c.ciclo {
			t.Errorf("%s: ciclo = %v, esperado %v (%v)", c.nome, ciclo, c.ciclo, err)
		}
	}
	// Outro tenant não enxerga as arestas de e.
	outro := novoEscritorio(t, pool)
	if ciclo, err := q.DependenciaFariaCiclo(ctx, db.DependenciaFariaCicloParams{TenantID: outro.tenant, TarefaID: tc, EsperaPorID: ta}); err != nil || ciclo {
		t.Fatalf("o ciclo de outro tenant vazou: %v %v", ciclo, err)
	}
}

// Spec 116, item 11: a subtarefa nasce com o cliente da tarefa de cima, em qualquer nível; sem ele, a do cliente travado seria lida
// por quem não o vê. A que já vem com o seu fica com ele.
func TestSubtarefaNasceComOClienteDaDeCima(t *testing.T) {
	pool := testebanco.Pool(t)
	q, e := db.New(pool), novoEscritorio(t, pool)
	var outro pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Outro') RETURNING id`, e.tenant).Scan(&outro); err != nil {
		t.Fatal(err)
	}
	raiz := criar(t, q, e, db.CriarTarefaParams{ClienteID: e.cliente}).ID
	filha := criar(t, q, e, db.CriarTarefaParams{TarefaPaiID: raiz}).ID
	for nome, c := range map[string]struct{ tarefa, quer pgtype.UUID }{
		"filha":               {filha, e.cliente},
		"neta":                {criar(t, q, e, db.CriarTarefaParams{TarefaPaiID: filha}).ID, e.cliente},
		"com cliente próprio": {criar(t, q, e, db.CriarTarefaParams{TarefaPaiID: raiz, ClienteID: outro}).ID, outro},
		"sem tarefa de cima":  {criar(t, q, e, db.CriarTarefaParams{}).ID, pgtype.UUID{}},
		"de cima sem cliente": {criar(t, q, e, db.CriarTarefaParams{TarefaPaiID: criar(t, q, e, db.CriarTarefaParams{}).ID}).ID, pgtype.UUID{}},
	} {
		var got pgtype.UUID
		if err := pool.QueryRow(t.Context(), `SELECT cliente_id FROM tarefas WHERE id = $1`, c.tarefa).Scan(&got); err != nil || got != c.quer {
			t.Errorf("%s: cliente = %v, quer %v (%v)", nome, got, c.quer, err)
		}
	}
}

func TestSubtarefasNiveisEDescendente(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	raiz := criar(t, q, e, db.CriarTarefaParams{}).ID
	filha := criar(t, q, e, db.CriarTarefaParams{TarefaPaiID: raiz}).ID
	neta := criar(t, q, e, db.CriarTarefaParams{TarefaPaiID: filha}).ID

	if p, err := q.ProfundidadeTarefa(ctx, db.ProfundidadeTarefaParams{TenantID: e.tenant, ID: neta}); err != nil || p != 3 {
		t.Fatalf("profundidade da neta = %d, esperado 3 (%v)", p, err)
	}
	if n, err := q.NiveisAbaixo(ctx, db.NiveisAbaixoParams{TenantID: e.tenant, ID: raiz}); err != nil || n != 2 {
		t.Fatalf("níveis abaixo da raiz = %d, esperado 2 (%v)", n, err)
	}
	for _, c := range []struct {
		tarefa, ancestral pgtype.UUID
		esperado          bool
	}{{neta, raiz, true}, {raiz, raiz, true}, {raiz, neta, false}} {
		if d, err := q.EhDescendente(ctx, db.EhDescendenteParams{TenantID: e.tenant, TarefaID: c.tarefa, AncestralID: c.ancestral}); err != nil || d != c.esperado {
			t.Errorf("EhDescendente = %v, esperado %v (%v)", d, c.esperado, err)
		}
	}
	cont, err := q.ContarSubtarefas(ctx, db.ContarSubtarefasParams{VePrivado: true, TenantID: e.tenant, TarefaIds: []pgtype.UUID{raiz}})
	if err != nil || len(cont) != 1 || cont[0].Total != 1 || cont[0].Fechadas != 0 {
		t.Fatalf("contagem das filhas diretas: %+v %v", cont, err)
	}
}
