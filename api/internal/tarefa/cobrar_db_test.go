package tarefa

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func (m mesa) avisos(t *testing.T, token, tipo string) (abertos, todos int) {
	t.Helper()
	err := m.pool.QueryRow(t.Context(), `SELECT count(*) FILTER (WHERE status = 'aberto'), count(*) FROM avisos
		WHERE tenant_id = $1 AND tipo = $2`, m.tenant[token], tipo).Scan(&abertos, &todos)
	if err != nil {
		t.Fatal(err)
	}
	return abertos, todos
}

func hojeAs(hora int, dias int) time.Time {
	agora := time.Now().In(FusoSP)
	return time.Date(agora.Year(), agora.Month(), agora.Day()+dias, hora, 0, 0, 0, FusoSP)
}

// Teste que prova (spec 045, item 11): tarefa que vira fatal → 1 aviso por dia; antes das 8 h nada; a urgente parada
// há 24 h avisa o admin. Outro escritório não recebe aviso.
func TestCobrar(t *testing.T) {
	m := novaMesa(t)
	fatal := m.nova(t, "a", `{"descricao":"Protocolar a contestação","responsavelId":"`+m.usuario["a"].String()+`",
		"prazo":"`+time.Now().Add(24*time.Hour).UTC().Format(time.RFC3339)+`"}`)
	parada := m.nova(t, "a", `{"descricao":"Ligar para o perito","prioridade":"urgente"}`)
	if _, err := m.pool.Exec(t.Context(), `UPDATE tarefas SET atualizada_em = now() - interval '25 hours' WHERE id = $1`, parada); err != nil {
		t.Fatal(err)
	}
	if err := Cobrar(t.Context(), m.pool, hojeAs(7, 0)); err != nil {
		t.Fatal(err)
	}
	if _, n := m.avisos(t, "a", "tarefa_fatal"); n != 0 {
		t.Fatalf("antes das 8 h abriu %d avisos", n)
	}
	for range 2 {
		if err := Cobrar(t.Context(), m.pool, hojeAs(9, 0)); err != nil {
			t.Fatal(err)
		}
	}
	if abertos, n := m.avisos(t, "a", "tarefa_fatal"); abertos != 1 || n != 1 {
		t.Fatalf("fatal: %d abertos de %d, quero 1 no dia", abertos, n)
	}
	if abertos, _ := m.avisos(t, "a", "tarefa_urgente_parada"); abertos != 1 {
		t.Fatalf("urgente parada: %d abertos, quero 1 para o admin", abertos)
	}
	if _, err := m.pool.Exec(t.Context(), `UPDATE avisos SET status = 'resolvido', resolvido_em = now() WHERE tenant_id = $1`, m.tenant["a"]); err != nil {
		t.Fatal(err)
	}
	if err := Cobrar(t.Context(), m.pool, hojeAs(10, 0)); err != nil {
		t.Fatal(err)
	}
	if _, n := m.avisos(t, "a", "tarefa_fatal"); n != 1 {
		t.Fatalf("resolvido e cobrado de novo no mesmo dia: %d avisos", n)
	}
	if err := Cobrar(t.Context(), m.pool, hojeAs(9, 1)); err != nil {
		t.Fatal(err)
	}
	if abertos, n := m.avisos(t, "a", "tarefa_fatal"); abertos != 1 || n != 2 {
		t.Fatalf("dia seguinte: %d abertos de %d, quero 1 novo", abertos, n)
	}
	if _, n := m.avisos(t, "b", "tarefa_fatal"); n != 0 || fatal == "" {
		t.Fatalf("outro escritório recebeu %d avisos", n)
	}
}

// Trava do concluir_tarefa: o agente conclui a tarefa de agente e é barrado na de pessoa.
func TestConcluirPeloAgente(t *testing.T) {
	m := novaMesa(t)
	var daPessoa pgtype.UUID
	if err := daPessoa.Scan(m.nova(t, "a", `{"descricao":"Revisar a petição"}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := ConcluirPeloAgente(t.Context(), m.pool, m.tenant["a"], daPessoa); !errors.Is(err, ErrNaoDoAgente) {
		t.Fatalf("concluir de pessoa = %v, quero ErrNaoDoAgente", err)
	}
	doAgente := m.inserir(t, `INSERT INTO tarefas (tenant_id, descricao, origem, motivo, chave_origem)
		VALUES ($1, 'Cumprir o prazo', 'agente_tarefas', 'Prazo lançado', 'prazo:x') RETURNING id`, m.tenant["a"])
	if _, err := ConcluirPeloAgente(t.Context(), m.pool, m.tenant["b"], doAgente); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("concluir de outro escritório = %v, quero ErrNaoEncontrada", err)
	}
	tf, err := ConcluirPeloAgente(t.Context(), m.pool, m.tenant["a"], doAgente)
	if err != nil || tf.Status != "concluida" || tf.ConcluidaPor != nil {
		t.Fatalf("concluir do agente = %+v %v", tf, err)
	}
}
