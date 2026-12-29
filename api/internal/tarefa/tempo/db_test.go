package tempo

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-G contra o Postgres (0139): isolamento de tenant, um cronômetro ativo por pessoa, fim > inicio, a soma
// recursiva das subtarefas e a folha no fuso de São Paulo.

func momento(t *testing.T, s string) pgtype.Timestamptz {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return pgtype.Timestamptz{Time: v, Valid: true}
}

// tarefaFilha cria uma tarefa (filha de pai, quando dado) com a estimativa geral dada.
func tarefaFilha(t *testing.T, pool *pgxpool.Pool, e escritorio, pai pgtype.UUID, estimativa int) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO tarefas (tenant_id, descricao, origem, motivo, tarefa_pai_id, estimativa_min)
		VALUES ($1, 'T', 'pessoa', 'm', $2, $3) RETURNING id`, e.tenant, pai, estimativa).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func lancar(t *testing.T, q *db.Queries, e escritorio, tarefaID pgtype.UUID, inicio string, seg int32, faturavel bool) db.TempoLancamento {
	t.Helper()
	i := momento(t, inicio)
	l, err := q.LancarTempo(t.Context(), db.LancarTempoParams{TenantID: e.tenant, TarefaID: tarefaID, UsuarioID: e.usuario,
		Inicio: i, Fim: pgtype.Timestamptz{Time: i.Time.Add(time.Duration(seg) * time.Second), Valid: true},
		DuracaoSeg: seg, Faturavel: faturavel, Tags: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestTempoUmCronometroAtivoPorPessoa(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	tarefaID := tarefaFilha(t, pool, e, pgtype.UUID{}, 10)
	iniciar := db.IniciarCronometroParams{TenantID: e.tenant, TarefaID: tarefaID, UsuarioID: e.usuario}

	if _, err := q.IniciarCronometro(ctx, iniciar); err != nil {
		t.Fatal(err)
	}
	if _, err := q.IniciarCronometro(ctx, iniciar); codigoPg(err) != "23505" {
		t.Fatalf("segundo ativo da pessoa: %v, quer 23505", err)
	}
	// Parar o anterior e iniciar outro, na mesma transação.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	qt := q.WithTx(tx)
	parado, err := qt.PararCronometro(ctx, db.PararCronometroParams{TenantID: e.tenant, UsuarioID: e.usuario})
	if err != nil || !parado.Fim.Valid || parado.DuracaoSeg.Int32 != 60 {
		t.Fatalf("parar o anterior: %+v (%v), quer fim e 60 s (o mínimo)", parado, err)
	}
	novo, err := qt.IniciarCronometro(ctx, iniciar)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	ativo, err := q.CronometroAtivo(ctx, db.CronometroAtivoParams{TenantID: e.tenant, UsuarioID: e.usuario})
	if err != nil || ativo.ID != novo.ID || ativo.TarefaDescricao != "T" {
		t.Fatalf("ativo depois de trocar: %+v (%v)", ativo, err)
	}
	if _, err := q.EditarTempo(ctx, db.EditarTempoParams{TenantID: e.tenant, ID: novo.ID, Faturavel: pgtype.Bool{Bool: true, Valid: true}}); err == nil {
		t.Fatal("editou o cronômetro ativo")
	}
}

func TestTempoFimDepoisDoInicio(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	tarefaID := tarefaFilha(t, pool, e, pgtype.UUID{}, 10)
	i := momento(t, "2026-11-04T12:00:00Z")
	_, err := q.LancarTempo(t.Context(), db.LancarTempoParams{TenantID: e.tenant, TarefaID: tarefaID, UsuarioID: e.usuario,
		Inicio: i, Fim: i, DuracaoSeg: 60, Tags: []string{}})
	if codigoPg(err) != "23514" {
		t.Fatalf("fim igual ao início: %v, quer 23514", err)
	}
}

func TestTempoSomaRecursivaDasSubtarefas(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	pai := tarefaFilha(t, pool, e, pgtype.UUID{}, 30)
	filha := tarefaFilha(t, pool, e, pai, 20)
	neta := tarefaFilha(t, pool, e, filha, 10)
	lancar(t, q, e, pai, "2026-11-04T12:00:00Z", 600, false)
	lancar(t, q, e, filha, "2026-11-04T13:00:00Z", 300, false)
	lancar(t, q, e, neta, "2026-11-04T14:00:00Z", 120, false)
	if _, err := q.IniciarCronometro(t.Context(), db.IniciarCronometroParams{TenantID: e.tenant, TarefaID: neta, UsuarioID: e.usuario}); err != nil {
		t.Fatal(err)
	}

	tot, err := q.TotaisDeTempo(t.Context(), db.TotaisDeTempoParams{TenantID: e.tenant, TarefaID: pai})
	if err != nil {
		t.Fatal(err)
	}
	if tot.LancadoSeg != 600 || tot.LancadoComSubtarefasSeg != 1020 || tot.EstimativaMin.Int32 != 30 || tot.EstimativaComSubtarefasMin != 60 {
		t.Fatalf("totais do pai: %+v, quer 600/1020 s e 30/60 min (sem o ativo)", tot)
	}
	// Só o responsável ganha estimativa: o outro não grava (o Go compara as linhas com os itens).
	if _, err := pool.Exec(t.Context(), `INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id) VALUES ($1, $2, $3)`,
		e.tenant, pai, e.usuario); err != nil {
		t.Fatal(err)
	}
	outro := atendenteNovo(t, pool, e).UsuarioID
	if n, err := q.TrocarEstimativas(t.Context(), db.TrocarEstimativasParams{TenantID: e.tenant, TarefaID: pai,
		UsuarioIds: []pgtype.UUID{e.usuario, outro}, Minutos: []int32{45, 15}}); err != nil || n != 1 {
		t.Fatalf("trocar estimativas: %d (%v), quer 1", n, err)
	}
	pessoas, err := q.TempoPorPessoa(t.Context(), db.TempoPorPessoaParams{TenantID: e.tenant, TarefaID: pai})
	if err != nil || len(pessoas) != 1 || pessoas[0].LancadoSeg != 600 || pessoas[0].EstimativaMin != 45 {
		t.Fatalf("por pessoa: %+v (%v)", pessoas, err)
	}
}

func TestTempoFolhaNoFusoDeSaoPaulo(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	e := novoEscritorio(t, pool)
	tarefaID := tarefaFilha(t, pool, e, pgtype.UUID{}, 10)
	// Segunda 09/11 às 01:30 UTC ainda é domingo 08/11 em São Paulo (UTC-3): fica na semana de 02/11.
	lancar(t, q, e, tarefaID, "2026-11-09T01:30:00Z", 600, true)
	lancar(t, q, e, tarefaID, "2026-11-09T03:30:00Z", 300, false)

	folha := func(semana string) []db.FolhaDaSemanaRow {
		t.Helper()
		d, err := time.Parse(time.DateOnly, semana)
		if err != nil {
			t.Fatal(err)
		}
		r, err := q.FolhaDaSemana(t.Context(), db.FolhaDaSemanaParams{TenantID: e.tenant, UsuarioID: e.usuario,
			LeitorID: e.usuario, Semana: pgtype.Date{Time: d, Valid: true}})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// Qualquer dia da semana serve: quarta 04/11 cai na semana de segunda 02/11.
	anterior := folha("2026-11-04")
	if len(anterior) != 1 || anterior[0].Dia.Time.Format(time.DateOnly) != "2026-11-08" || anterior[0].Segundos != 600 || anterior[0].FaturavelSeg != 600 {
		t.Fatalf("semana de 02/11: %+v", anterior)
	}
	seguinte := folha("2026-11-09")
	if len(seguinte) != 1 || seguinte[0].Dia.Time.Format(time.DateOnly) != "2026-11-09" || seguinte[0].Segundos != 300 || seguinte[0].FaturavelSeg != 0 {
		t.Fatalf("semana de 09/11: %+v", seguinte)
	}
}

func TestTempoTenantANaoVeNemMexeEmB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	tarefaB := tarefaFilha(t, pool, b, pgtype.UUID{}, 10)
	lB := lancar(t, q, b, tarefaB, "2026-11-04T12:00:00Z", 600, false)
	if _, err := q.IniciarCronometro(ctx, db.IniciarCronometroParams{TenantID: a.tenant, TarefaID: tarefaB, UsuarioID: a.usuario}); codigoPg(err) != "23503" {
		t.Fatalf("A cronometrou a tarefa de B: %v, quer 23503", err)
	}
	if _, err := q.BuscarTempo(ctx, db.BuscarTempoParams{TenantID: a.tenant, ID: lB.ID}); err == nil {
		t.Fatal("A leu o lançamento de B")
	}
	if _, err := q.EditarTempo(ctx, db.EditarTempoParams{TenantID: a.tenant, ID: lB.ID, DuracaoSeg: pgtype.Int4{Int32: 120, Valid: true}}); err == nil {
		t.Fatal("A editou o lançamento de B")
	}
	if _, err := q.ApagarTempo(ctx, db.ApagarTempoParams{TenantID: a.tenant, ID: lB.ID}); err == nil {
		t.Fatal("A apagou o lançamento de B")
	}
	if l, err := q.ListarTempoDaTarefa(ctx, db.ListarTempoDaTarefaParams{TenantID: a.tenant, TarefaID: tarefaB}); err != nil || len(l) != 0 {
		t.Fatalf("A listou o tempo de B: %d (%v)", len(l), err)
	}
	if _, err := q.TotaisDeTempo(ctx, db.TotaisDeTempoParams{TenantID: a.tenant, TarefaID: tarefaB}); err == nil {
		t.Fatal("A leu os totais de B")
	}
	if n, err := q.TrocarEstimativas(ctx, db.TrocarEstimativasParams{TenantID: a.tenant, TarefaID: tarefaB,
		UsuarioIds: []pgtype.UUID{a.usuario}, Minutos: []int32{30}}); err != nil || n != 0 {
		t.Fatalf("A estimou a tarefa de B: %d (%v)", n, err)
	}
	semana := pgtype.Date{Time: time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC), Valid: true}
	if f, err := q.FolhaDaSemana(ctx, db.FolhaDaSemanaParams{TenantID: a.tenant, UsuarioID: b.usuario, LeitorID: a.usuario,
		VePrivado: true, Semana: semana}); err != nil || len(f) != 0 {
		t.Fatalf("A leu a folha de B: %+v (%v)", f, err)
	}
	if l, err := q.ListarTempoDaTarefa(ctx, db.ListarTempoDaTarefaParams{TenantID: b.tenant, TarefaID: tarefaB}); err != nil || len(l) != 1 || l[0].DuracaoSeg.Int32 != 600 {
		t.Fatalf("o lançamento de B mudou: %+v (%v)", l, err)
	}
}
