package tarefa

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-J contra o Postgres: as queries de sprint, a medida, a velocidade, o fechamento concorrente (uma só atual)
// e o isolamento de tenant.

type pastaSprints struct {
	clicknm
	pasta pgtype.UUID
}

func dia(s string) pgtype.Date {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return pgtype.Date{Time: d, Valid: true}
}

func novaPastaSprints(t *testing.T, pool *pgxpool.Pool, medida string) pastaSprints {
	t.Helper()
	q := db.New(pool)
	p := pastaSprints{clicknm: novoClickNM(t, pool)}
	var err error
	if p.pasta, err = q.CriarPasta(t.Context(), db.CriarPastaParams{TenantID: p.tenant, EspacoID: p.espaco, Nome: "Sprints", Ordem: "b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.CriarSprintsConfig(t.Context(), db.CriarSprintsConfigParams{TenantID: p.tenant, PastaID: p.pasta,
		EspacoID: p.espaco, DuracaoSemanas: 2, DiaInicio: 1, ModeloNome: "Sprint {N}", Medida: medida,
		AoFechar: "perguntar"}); err != nil {
		t.Fatal(err)
	}
	return p
}

func (p pastaSprints) sprint(t *testing.T, q *db.Queries, numero int32, inicio, fim, estado string) pgtype.UUID {
	t.Helper()
	id, err := q.CriarSprint(t.Context(), db.CriarSprintParams{TenantID: p.tenant, EspacoID: p.espaco, PastaID: p.pasta,
		Nome: "Sprint", Ordem: "a", Numero: numero, Inicio: dia(inicio), Fim: dia(fim), Estado: estado})
	if err != nil {
		t.Fatalf("sprint %d: %v", numero, err)
	}
	return id
}

// tarefaNaSprint cria uma tarefa com estimativa e pontos; concluida grava o fechamento direto.
func tarefaNaSprint(t *testing.T, pool *pgxpool.Pool, e escritorio, lista pgtype.UUID, minutos, pontos int32, concluida bool) pgtype.UUID {
	t.Helper()
	r := criar(t, db.New(pool), e, db.CriarTarefaParams{ListaID: lista,
		EstimativaMin: pgtype.Int4{Int32: minutos, Valid: true}, Pontos: pgtype.Int4{Int32: pontos, Valid: true}})
	if concluida {
		if _, err := pool.Exec(t.Context(), `UPDATE tarefas SET status = 'concluida', concluida_em = now()
			WHERE tenant_id = $1 AND id = $2`, e.tenant, r.ID); err != nil {
			t.Fatal(err)
		}
	}
	return r.ID
}

func TestSprintsMedidaVelocidadeEPrevisao(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	p := novaPastaSprints(t, pool, "pontos")
	s1 := p.sprint(t, q, 1, "2026-10-05", "2026-10-18", "fechada")
	s2 := p.sprint(t, q, 2, "2026-10-19", "2026-11-01", "fechada")
	s3 := p.sprint(t, q, 3, "2026-11-02", "2026-11-15", "atual")
	s4 := p.sprint(t, q, 4, "2026-11-16", "2026-11-29", "futura")
	tarefaNaSprint(t, pool, p.escritorio, s1, 60, 3, true)
	tarefaNaSprint(t, pool, p.escritorio, s2, 60, 5, true)
	tarefaNaSprint(t, pool, p.escritorio, s2, 60, 8, false)
	tarefaNaSprint(t, pool, p.escritorio, s3, 30, 2, true)
	aberta := tarefaNaSprint(t, pool, p.escritorio, s3, 45, 4, false)

	sprints, err := q.ListarSprintsDaPasta(ctx, db.ListarSprintsDaPastaParams{TenantID: p.tenant, PastaID: p.pasta})
	if err != nil || len(sprints) != 4 || sprints[0].ID != s4 {
		t.Fatalf("listar: %v %+v", err, sprints)
	}
	if a := sprints[1]; a.Total != 6 || a.Concluido != 2 || a.Estado != "atual" {
		t.Fatalf("atual em pontos: %+v", a)
	}
	v, err := q.VelocidadeDaPasta(ctx, db.VelocidadeDaPastaParams{TenantID: p.tenant, PastaID: p.pasta})
	if err != nil || v != 4 {
		t.Fatalf("velocidade (3+5)/2: %v %v", v, err)
	}
	conferirTravaEAbertas(t, q, p, s1, s3, aberta)
}

// Com a medida trocada para estimativa, travar a atual grava os minutos; a fechada não trava.
func conferirTravaEAbertas(t *testing.T, q *db.Queries, p pastaSprints, s1, s3, aberta pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	if _, err := q.EditarSprintsConfig(ctx, db.EditarSprintsConfigParams{TenantID: p.tenant, PastaID: p.pasta,
		Medida: pgtype.Text{String: "estimativa", Valid: true}}); err != nil {
		t.Fatal(err)
	}
	trava, err := q.TravarPrevisaoSprint(ctx, db.TravarPrevisaoSprintParams{TenantID: p.tenant, ListaID: s3})
	if err != nil {
		t.Fatal(err)
	}
	if f, _ := trava.PrevisaoTravada.Float64Value(); f.Float64 != 75 {
		t.Fatalf("previsão em minutos: %+v", trava.PrevisaoTravada)
	}
	if _, err := q.TravarPrevisaoSprint(ctx, db.TravarPrevisaoSprintParams{TenantID: p.tenant, ListaID: s1}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("travou sprint fechada: %v", err)
	}
	abertas, err := q.TarefasAbertasDaSprint(ctx, db.TarefasAbertasDaSprintParams{TenantID: p.tenant, ListaID: s3})
	if err != nil || len(abertas) != 1 || abertas[0].ID != aberta {
		t.Fatalf("abertas: %v %+v", err, abertas)
	}
}

// Dois jobs fecham a mesma sprint ao mesmo tempo: um fecha e promove, o outro recebe sem linha; fica uma atual só.
func TestFecharSprintConcorrenteDeixaUmaAtual(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	p := novaPastaSprints(t, pool, "estimativa")
	atual := p.sprint(t, q, 1, "2026-10-19", "2026-11-01", "atual")
	futura := p.sprint(t, q, 2, "2026-11-02", "2026-11-15", "futura")
	p.sprint(t, q, 3, "2026-11-16", "2026-11-29", "futura")
	tarefaNaSprint(t, pool, p.escritorio, futura, 90, 1, false)

	hoje := dia("2026-11-07")
	vencidas, err := q.SprintsVencidas(ctx, hoje)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(vencidas, func(v db.SprintsVencidasRow) bool { return v.ID == atual }) {
		t.Fatal("a vencida não veio para o job")
	}

	var fecharam, promoveram int
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			f, pr := fecharEPromover(t, pool, p, atual, hoje)
			mu.Lock()
			fecharam, promoveram = fecharam+f, promoveram+pr
			mu.Unlock()
		})
	}
	wg.Wait()
	if fecharam != 1 || promoveram != 1 {
		t.Fatalf("fecharam %d, promoveram %d", fecharam, promoveram)
	}
	cur, err := q.SprintAtualDaPasta(ctx, db.SprintAtualDaPastaParams{TenantID: p.tenant, PastaID: p.pasta})
	if err != nil || cur.ID != futura {
		t.Fatalf("atual depois: %v %+v", err, cur)
	}
	if f, _ := cur.PrevisaoTravada.Float64Value(); f.Float64 != 90 || !cur.PrevisaoTravadaEm.Valid {
		t.Fatalf("previsão automática ao virar atual: %+v", cur)
	}
	if _, err := pool.Exec(ctx, `UPDATE listas SET sprint_estado = 'atual' WHERE tenant_id = $1 AND sprint_numero = 3
		AND pasta_id = $2`, p.tenant, p.pasta); err == nil {
		t.Fatal("o banco aceitou duas atuais na pasta")
	}
}

// fecharEPromover é o passo do job numa transação: fecha a atual vencida e, se fechou, promove a futura.
func fecharEPromover(t *testing.T, pool *pgxpool.Pool, p pastaSprints, lista pgtype.UUID, hoje pgtype.Date) (fechou, promoveu int) {
	ctx := t.Context()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Error(err)
		return 0, 0
	}
	defer func() { _ = tx.Rollback(ctx) }() // depois do Commit não faz nada
	q := db.New(tx)
	if _, err := q.FecharSprintAtual(ctx, db.FecharSprintAtualParams{TenantID: p.tenant, ListaID: lista, Hoje: hoje}); err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Error(err)
		}
		return 0, 0
	}
	if _, err := q.PromoverProximaSprint(ctx, db.PromoverProximaSprintParams{TenantID: p.tenant, PastaID: p.pasta}); err != nil {
		t.Error(err)
		return 1, 0
	}
	if err := tx.Commit(ctx); err != nil {
		t.Error(err)
		return 0, 0
	}
	return 1, 1
}

func TestSprintsTenantANaoVeNemMexeEmB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a := novaPastaSprints(t, pool, "pontos")
	b := novaPastaSprints(t, pool, "pontos")
	sb := b.sprint(t, q, 1, "2026-10-19", "2026-11-01", "atual")
	b.sprint(t, q, 2, "2026-11-02", "2026-11-15", "futura")
	tarefaNaSprint(t, pool, b.escritorio, sb, 10, 1, false)

	semLinha := func(nome string, err error) {
		t.Helper()
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s: o A alcançou o B (%v)", nome, err)
		}
	}
	_, err := q.SprintsConfigDaPasta(ctx, db.SprintsConfigDaPastaParams{TenantID: a.tenant, PastaID: b.pasta})
	semLinha("config", err)
	_, err = q.SprintsConfigDoEspaco(ctx, db.SprintsConfigDoEspacoParams{TenantID: a.tenant, EspacoID: b.espaco})
	semLinha("config do espaço", err)
	_, err = q.EditarSprintsConfig(ctx, db.EditarSprintsConfigParams{TenantID: a.tenant, PastaID: b.pasta,
		AoFechar: pgtype.Text{String: "mover", Valid: true}})
	semLinha("editar config", err)
	_, err = q.SprintAtualDaPasta(ctx, db.SprintAtualDaPastaParams{TenantID: a.tenant, PastaID: b.pasta})
	semLinha("atual", err)
	_, err = q.UltimaSprintDaPasta(ctx, db.UltimaSprintDaPastaParams{TenantID: a.tenant, PastaID: b.pasta})
	semLinha("última", err)
	_, err = q.TravarPrevisaoSprint(ctx, db.TravarPrevisaoSprintParams{TenantID: a.tenant, ListaID: sb})
	semLinha("travar", err)
	_, err = q.FecharSprintAtual(ctx, db.FecharSprintAtualParams{TenantID: a.tenant, ListaID: sb, Hoje: dia("2026-11-07")})
	semLinha("fechar", err)
	_, err = q.PromoverProximaSprint(ctx, db.PromoverProximaSprintParams{TenantID: a.tenant, PastaID: b.pasta})
	semLinha("promover", err)
	_, err = q.SprintDaLista(ctx, db.SprintDaListaParams{TenantID: a.tenant, ListaID: sb})
	semLinha("sprint da lista", err)
	_, err = q.TravarSprintsConfig(ctx, db.TravarSprintsConfigParams{TenantID: a.tenant, PastaID: b.pasta})
	semLinha("travar config", err)
	conferirSprintDoB(t, q, a, b, sb)
	if l, err := q.ListarSprintsDaPasta(ctx, db.ListarSprintsDaPastaParams{TenantID: a.tenant, PastaID: b.pasta}); err != nil || len(l) != 0 {
		t.Errorf("listar: %v %d", err, len(l))
	}
	if l, err := q.TarefasAbertasDaSprint(ctx, db.TarefasAbertasDaSprintParams{TenantID: a.tenant, ListaID: sb}); err != nil || len(l) != 0 {
		t.Errorf("abertas: %v %d", err, len(l))
	}
	if v, err := q.VelocidadeDaPasta(ctx, db.VelocidadeDaPastaParams{TenantID: a.tenant, PastaID: b.pasta}); err != nil || v != 0 {
		t.Errorf("velocidade: %v %v", err, v)
	}
	if _, err := q.CriarSprintsConfig(ctx, db.CriarSprintsConfigParams{TenantID: a.tenant, PastaID: b.pasta,
		EspacoID: b.espaco, DuracaoSemanas: 2, ModeloNome: "S", Medida: "pontos", AoFechar: "manter"}); err == nil {
		t.Error("config do A na pasta do B")
	}
	// Ativar de novo no mesmo espaço não cria outra config.
	if _, err := q.CriarSprintsConfig(ctx, db.CriarSprintsConfigParams{TenantID: b.tenant, PastaID: b.pasta,
		EspacoID: b.espaco, DuracaoSemanas: 2, ModeloNome: "S", Medida: "pontos", AoFechar: "manter"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("ativar de novo: %v", err)
	}
}

// O A não conta as abertas da sprint do B; o B lê e conta as próprias.
func conferirSprintDoB(t *testing.T, q *db.Queries, a, b pastaSprints, sb pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	if n, err := q.ContarAbertasDaSprint(ctx, db.ContarAbertasDaSprintParams{TenantID: a.tenant, ListaID: sb}); err != nil || n != 0 {
		t.Errorf("contar abertas: %v %d", err, n)
	}
	if s, err := q.SprintDaLista(ctx, db.SprintDaListaParams{TenantID: b.tenant, ListaID: sb}); err != nil || s.Estado != "atual" {
		t.Errorf("o B não lê a própria sprint: %v %+v", err, s)
	}
	if n, err := q.ContarAbertasDaSprint(ctx, db.ContarAbertasDaSprintParams{TenantID: b.tenant, ListaID: sb}); err != nil || n != 1 {
		t.Errorf("o B não conta as próprias abertas: %v %d", err, n)
	}
}
