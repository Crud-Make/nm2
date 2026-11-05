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

// Spec 055-A1 contra o Postgres: templates de fábrica, primeira execução (cenário 69) e o isolamento de tenant.

type clicknm struct {
	escritorio
	espaco, lista pgtype.UUID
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
	if c.espaco, err = q.CriarEspacoPadrao(ctx, db.CriarEspacoPadraoParams{TenantID: c.tenant, Nome: "Equipe", Ordem: "a0"}); err != nil {
		t.Fatal(err)
	}
	if c.lista, err = q.CriarListaEntrada(ctx, db.CriarListaEntradaParams{TenantID: c.tenant, EspacoID: c.espaco, Nome: "Entrada", Ordem: "a0"}); err != nil {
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

func TestModelosDeFabrica(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	for range 2 {
		if err := q.SemearModelosStatus(t.Context(), e.tenant); err != nil {
			t.Fatal(err)
		}
	}
	esperado := map[string][]string{
		"Simples":     {"A fazer:nao_iniciado", "Em andamento:ativo", "Concluído:fechado"},
		"Kanban":      {"Backlog:nao_iniciado", "A fazer:ativo", "Em andamento:ativo", "Revisão:ativo", "Concluído:fechado"},
		"Jurídico":    {"A fazer:nao_iniciado", "Em andamento:ativo", "Revisão:ativo", "Protocolado:ativo", "Concluído:fechado"},
		"Atendimento": {"Novo:nao_iniciado", "Em atendimento:ativo", "Aguardando cliente:ativo", "Resolvido:fechado"},
	}
	for nome, status := range esperado {
		got := modelo(t, q, e.tenant, nome)
		if len(got) != len(status) {
			t.Fatalf("%s: %d status, esperado %d (semear duas vezes não pode duplicar)", nome, len(got), len(status))
		}
		for i, s := range got {
			if s.Nome+":"+s.Grupo != status[i] || !s.DeFabrica {
				t.Fatalf("%s[%d] = %s:%s, esperado %s", nome, i, s.Nome, s.Grupo, status[i])
			}
		}
	}
}

func TestPrimeiraExecucaoLevaTarefasParaEntrada(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	aberta := criar(t, q, c.escritorio, db.CriarTarefaParams{})
	feita := criar(t, q, c.escritorio, db.CriarTarefaParams{})
	if _, err := q.MudarStatus(ctx, db.MudarStatusParams{TenantID: c.tenant, ID: feita.ID, Status: "concluida", UsuarioID: c.usuario}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.CriarEspacoPadrao(ctx, db.CriarEspacoPadraoParams{TenantID: c.tenant, Nome: "Equipe", Ordem: "a1"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("o segundo espaço padrão devia não entrar: %v", err)
	}
	for i, esperado := range []int64{2, 0} {
		n, err := q.MoverTarefasSemListaParaEntrada(ctx, db.MoverTarefasSemListaParaEntradaParams{TenantID: c.tenant, ListaID: c.lista})
		if err != nil || n != esperado {
			t.Fatalf("execução %d: %d tarefas movidas, esperado %d (%v)", i+1, n, esperado, err)
		}
	}
	grupo := map[pgtype.UUID]string{}
	status, err := q.StatusEmVigorDaLista(ctx, db.StatusEmVigorDaListaParams{TenantID: c.tenant, ListaID: c.lista})
	if err != nil || len(status) != 3 {
		t.Fatalf("a Entrada devia herdar os 3 do espaço: %v %d", err, len(status))
	}
	for _, s := range status {
		grupo[s.ID] = s.Grupo
	}
	for id, esperado := range map[pgtype.UUID]string{aberta.ID: "nao_iniciado", feita.ID: "fechado"} {
		l, err := q.TravarLugarTarefa(ctx, db.TravarLugarTarefaParams{TenantID: c.tenant, ID: id})
		if err != nil || l.ListaID != c.lista || grupo[l.StatusID] != esperado {
			t.Fatalf("tarefa fora do lugar: %+v %v", l, err)
		}
	}
}

func TestClickNMTenantANaoVeNemMexeEmB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoClickNM(t, pool), novoClickNM(t, pool)
	tarefaB := criar(t, q, b.escritorio, db.CriarTarefaParams{})

	if es, err := q.ListarEspacosVisiveis(ctx, db.ListarEspacosVisiveisParams{TenantID: a.tenant, UsuarioID: a.usuario, VeTodos: true}); err != nil || len(es) != 1 || es[0].ID != a.espaco {
		t.Fatalf("A listou espaços de B: %v %+v", err, es)
	}
	if ls, err := q.ListarListasDosEspacos(ctx, db.ListarListasDosEspacosParams{TenantID: a.tenant, EspacoIds: []pgtype.UUID{b.espaco}}); err != nil || len(ls) != 0 {
		t.Fatalf("A listou listas de B: %v %d", err, len(ls))
	}
	if _, err := q.BuscarLista(ctx, db.BuscarListaParams{TenantID: a.tenant, ID: b.lista, UsuarioID: a.usuario}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A leu a lista de B: %v", err)
	}
	if _, err := q.EditarEspaco(ctx, db.EditarEspacoParams{TenantID: a.tenant, ID: b.espaco, Nome: pgtype.Text{String: "x", Valid: true}}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A editou o espaço de B: %v", err)
	}
	if _, err := q.CriarLista(ctx, db.CriarListaParams{TenantID: a.tenant, EspacoID: b.espaco, Nome: "x", Ordem: "a1"}); err == nil {
		t.Fatal("A criou lista no espaço de B")
	}
	if st, err := q.StatusDoDono(ctx, db.StatusDoDonoParams{TenantID: a.tenant, Dono: b.espaco}); err != nil || len(st) != 0 {
		t.Fatalf("A leu os status de B: %v %d", err, len(st))
	}
	tenantANaoMexeNaTarefaDeB(t, q, a, tarefaB.ID)
	if ms := modelo(t, q, a.tenant, "Simples"); len(ms) != 3 {
		t.Fatalf("A devia ver só os próprios templates: %d", len(ms))
	}
}

func tenantANaoMexeNaTarefaDeB(t *testing.T, q *db.Queries, a clicknm, tarefaB pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	if n, err := q.MoverTarefasSemListaParaEntrada(ctx, db.MoverTarefasSemListaParaEntradaParams{TenantID: a.tenant, ListaID: a.lista, TarefaID: tarefaB}); err != nil || n != 0 {
		t.Fatalf("A moveu a tarefa de B: %v %d", err, n)
	}
	statusA, err := q.StatusEmVigorDaLista(ctx, db.StatusEmVigorDaListaParams{TenantID: a.tenant, ListaID: a.lista})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.GravarLugarTarefa(ctx, db.GravarLugarTarefaParams{TenantID: a.tenant, ID: tarefaB, ListaID: a.lista, StatusID: statusA[0].ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A pôs a tarefa de B na lista dele: %v", err)
	}
	if _, err := q.TravarLugarTarefa(ctx, db.TravarLugarTarefaParams{TenantID: a.tenant, ID: tarefaB}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A travou a tarefa de B: %v", err)
	}
}
