package tarefa

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-J, job diário: fecha, promove e cria; idempotente; mover, manter e perguntar; painel por sprint; corrida.

// agoraDoJob é segunda, 09/11/2026, 00:15 em São Paulo: a sprint 1 (26/10–08/11) venceu ontem.
var agoraDoJob = time.Date(2026, 11, 9, 3, 15, 0, 0, time.UTC)

type pastaSprint struct {
	clicknm
	pasta, sprint1, sprint2 pgtype.UUID
}

// novaPastaDeSprints monta pela tabela a pasta com a sprint 1 atual vencida e a 2 futura (duas semanas, segunda).
func novaPastaDeSprints(t *testing.T, pool *pgxpool.Pool, aoFechar string, painel bool) pastaSprint {
	t.Helper()
	ctx := t.Context()
	p := pastaSprint{clicknm: novoClickNM(t, pool)}
	if err := pool.QueryRow(ctx, `INSERT INTO pastas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Sprints', 'b')
		RETURNING id`, p.tenant, p.espaco).Scan(&p.pasta); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO sprints_config (tenant_id, pasta_id, duracao_semanas, dia_inicio, medida,
		pular_nao_uteis, ao_fechar, painel_por_sprint) VALUES ($1, $2, 2, 1, 'pontos', false, $3, $4)`,
		p.tenant, p.pasta, aoFechar, painel); err != nil {
		t.Fatal(err)
	}
	p.sprint1 = listaDeSprint(t, pool, p, 1, "2026-10-26", "2026-11-08", "atual")
	p.sprint2 = listaDeSprint(t, pool, p, 2, "2026-11-09", "2026-11-22", "futura")
	return p
}

func listaDeSprint(t *testing.T, pool *pgxpool.Pool, p pastaSprint, n int, inicio, fim, estado string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO listas (tenant_id, espaco_id, pasta_id, nome, ordem, sprint_numero,
		sprint_inicio, sprint_fim, sprint_estado) VALUES ($1, $2, $3, 'Sprint ' || $4::int, 'a' || $4::int, $4, $5::date,
		$6::date, $7) RETURNING id`, p.tenant, p.espaco, p.pasta, n, inicio, fim, estado).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// tarefaNaSprint cria a tarefa e a põe na lista; concluida fica no grupo fechado.
func tarefaNaSprint(t *testing.T, pool *pgxpool.Pool, p pastaSprint, lista pgtype.UUID, concluida bool) pgtype.UUID {
	t.Helper()
	id := criar(t, db.New(pool), p.escritorio, db.CriarTarefaParams{Prazo: prazoEm(48 * time.Hour)}).ID
	status := "pendente"
	if concluida {
		status = "concluida"
	}
	if _, err := pool.Exec(t.Context(), `UPDATE tarefas SET lista_id = $3, status = $4,
		status_id = (SELECT s.id FROM status s JOIN status_conjuntos c ON c.tenant_id = s.tenant_id AND c.id = s.conjunto_id
			WHERE c.tenant_id = $1 AND c.espaco_id = $5 AND s.grupo = CASE $4 WHEN 'concluida' THEN 'fechado' ELSE 'nao_iniciado' END
			ORDER BY s.ordem LIMIT 1)
		WHERE tenant_id = $1 AND id = $2`, p.tenant, id, lista, status, p.espaco); err != nil {
		t.Fatal(err)
	}
	return id
}

func rodarJob(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if err := FecharSprints(t.Context(), pool, agoraDoJob); err != nil {
		t.Fatal(err)
	}
}

type sprintVista struct {
	id     pgtype.UUID
	numero int32
	inicio string
	estado string
}

func sprintsDaPasta(t *testing.T, pool *pgxpool.Pool, p pastaSprint) []sprintVista {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT id, sprint_numero, to_char(sprint_inicio, 'YYYY-MM-DD'), sprint_estado
		FROM listas WHERE tenant_id = $1 AND pasta_id = $2 ORDER BY sprint_numero`, p.tenant, p.pasta)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []sprintVista
	for rows.Next() {
		var s sprintVista
		if err := rows.Scan(&s.id, &s.numero, &s.inicio, &s.estado); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func conferirFechouPromoveuCriou(t *testing.T, ss []sprintVista) {
	t.Helper()
	if len(ss) != 3 {
		t.Fatalf("sprints = %+v, quero 3", ss)
	}
	if ss[0].estado != "fechada" || ss[1].estado != "atual" || ss[2].estado != "futura" {
		t.Errorf("estados = %s, %s, %s; quero fechada, atual, futura", ss[0].estado, ss[1].estado, ss[2].estado)
	}
	if ss[2].numero != 3 || ss[2].inicio != "2026-11-23" {
		t.Errorf("nova futura = %+v, quero a 3 começando em 23/11", ss[2])
	}
}

func listaDaTarefa(t *testing.T, pool *pgxpool.Pool, tenant, tarefa pgtype.UUID) pgtype.UUID {
	t.Helper()
	var l pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT lista_id FROM tarefas WHERE tenant_id = $1 AND id = $2`, tenant, tarefa).Scan(&l); err != nil {
		t.Fatal(err)
	}
	return l
}

func TestJobDeSprintFechaPromoveECriaUmaVezPorDia(t *testing.T) {
	pool := testebanco.Pool(t)
	p := novaPastaDeSprints(t, pool, "manter", false)
	aberta := tarefaNaSprint(t, pool, p, p.sprint1, false)
	rodarJob(t, pool)
	rodarJob(t, pool)
	conferirFechouPromoveuCriou(t, sprintsDaPasta(t, pool, p))
	if l := listaDaTarefa(t, pool, p.tenant, aberta); l != p.sprint1 {
		t.Errorf("manter: a aberta foi para %s, quero que fique na sprint 1", l.String())
	}
	if n := len(avisosDaSprint(t, pool, p)); n != 0 {
		t.Errorf("manter abriu %d avisos, quero 0", n)
	}
}

func TestJobDeSprintMoverLevaAsAbertasComFonteSistema(t *testing.T) {
	pool := testebanco.Pool(t)
	p := novaPastaDeSprints(t, pool, "mover", false)
	aberta := tarefaNaSprint(t, pool, p, p.sprint1, false)
	fechada := tarefaNaSprint(t, pool, p, p.sprint1, true)
	rodarJob(t, pool)
	if l := listaDaTarefa(t, pool, p.tenant, aberta); l != p.sprint2 {
		t.Errorf("mover: a aberta está em %s, quero a sprint 2", l.String())
	}
	if l := listaDaTarefa(t, pool, p.tenant, fechada); l != p.sprint1 {
		t.Errorf("mover: a concluída saiu da sprint 1 para %s", l.String())
	}
	esperarFonte(t, pool, p.clicknm, aberta, EventoMovida, FonteSistema)
}

func avisosDaSprint(t *testing.T, pool *pgxpool.Pool, p pastaSprint) []string {
	t.Helper()
	return avisosAbertos(t, pool, p.tenant, "sprint_fechou", p.sprint1)
}

func TestJobDeSprintPerguntarAbreUmAvisoComAsAbertas(t *testing.T) {
	pool := testebanco.Pool(t)
	p := novaPastaDeSprints(t, pool, "perguntar", false)
	aberta := tarefaNaSprint(t, pool, p, p.sprint1, false)
	tarefaNaSprint(t, pool, p, p.sprint1, false)
	tarefaNaSprint(t, pool, p, p.sprint1, true)
	rodarJob(t, pool)
	rodarJob(t, pool)
	avisos := avisosDaSprint(t, pool, p)
	if len(avisos) != 1 || !strings.Contains(avisos[0], "2 tarefas abertas") {
		t.Fatalf("avisos = %q, quero um com 2 tarefas abertas", avisos)
	}
	if l := listaDaTarefa(t, pool, p.tenant, aberta); l != p.sprint1 {
		t.Errorf("perguntar moveu a aberta para %s antes da resposta", l.String())
	}
}

func TestJobDeSprintPainelPorSprint(t *testing.T) {
	pool := testebanco.Pool(t)
	p := novaPastaDeSprints(t, pool, "manter", true)
	rodarJob(t, pool)
	ss := sprintsDaPasta(t, pool, p)
	conferirFechouPromoveuCriou(t, ss)
	var paineis int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM visualizacoes WHERE tenant_id = $1 AND lista_id = $2
		AND tipo = 'painel' AND config->'cards' <> '[]'::jsonb`, p.tenant, ss[2].id).Scan(&paineis); err != nil {
		t.Fatal(err)
	}
	if paineis != 1 {
		t.Errorf("painéis da sprint nova = %d, quero 1 com os cards do modelo simples", paineis)
	}
}

func TestJobDeSprintConcorrenteDeixaUmaAtual(t *testing.T) {
	pool := testebanco.Pool(t)
	p := novaPastaDeSprints(t, pool, "mover", false)
	tarefaNaSprint(t, pool, p, p.sprint1, false)
	var wg sync.WaitGroup
	erros := make([]error, 4)
	for i := range erros {
		wg.Go(func() { erros[i] = FecharSprints(t.Context(), pool, agoraDoJob) })
	}
	wg.Wait()
	for _, err := range erros {
		if err != nil {
			t.Fatal(err)
		}
	}
	conferirFechouPromoveuCriou(t, sprintsDaPasta(t, pool, p))
}

// Um tenant sem config (pasta quebrada) não impede o fechamento do outro.
func TestJobDeSprintTenantQueFalhaNaoParaOsOutros(t *testing.T) {
	pool := testebanco.Pool(t)
	quebrada := novaPastaDeSprints(t, pool, "manter", false)
	if _, err := pool.Exec(t.Context(), `UPDATE sprints_config SET ao_fechar = 'mover' WHERE tenant_id = $1`, quebrada.tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE listas SET sprint_estado = 'fechada' WHERE tenant_id = $1 AND id = $2`,
		quebrada.tenant, quebrada.sprint2); err != nil {
		t.Fatal(err)
	}
	boa := novaPastaDeSprints(t, pool, "manter", false)
	_ = FecharSprints(t.Context(), pool, agoraDoJob)
	conferirFechouPromoveuCriou(t, sprintsDaPasta(t, pool, boa))
}
