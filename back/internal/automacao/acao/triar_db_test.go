package acao

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

func (m mesa) triagem(t *testing.T) (responsavel pgtype.UUID, prioridade string, prazo pgtype.Timestamptz) {
	t.Helper()
	err := m.ex.pool.QueryRow(t.Context(), `SELECT responsavel_id, prioridade, prazo FROM tarefas WHERE id = $1`, m.tarefa).
		Scan(&responsavel, &prioridade, &prazo)
	if err != nil {
		t.Fatal(err)
	}
	return responsavel, prioridade, prazo
}

// Teste que prova (spec 055-L1): menos_carga escolhe quem tem menos tarefas abertas, preenche prioridade e prazo em
// dias úteis, e a segunda rodada não mexe no que já está preenchido.
func TestTriarMenosCarga(t *testing.T) {
	m := novaMesa(t)
	m.sql(t, `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id) VALUES ($1, 'Outra', 'pessoa', $2)`, m.tenant, m.ana)
	c := Config{Tipo: Triar, Candidatos: []pgtype.UUID{m.saiu, m.ana, m.bia}, Criterio: tarefa.CriterioMenosCarga,
		Prioridade: "alta", PrazoDiasUteis: new(3)}
	r := m.rodar(t, c)
	esperar(t, r, Sucesso, "")
	resp, prio, prazo := m.triagem(t)
	if resp != m.bia || r.Escolhido != m.bia || prio != "alta" || !prazo.Valid {
		t.Fatalf("triagem = %v %s %v, quero bia (menos carga), alta e prazo", resp, prio, prazo)
	}
	if want := tarefa.PrazoEmDiasUteis(time.Now().In(tarefa.FusoSP), 3); !prazo.Time.Equal(want) {
		t.Fatalf("prazo = %v, quero %v", prazo.Time, want)
	}
	c.Prioridade, c.Candidatos = "baixa", []pgtype.UUID{m.ana}
	r = m.rodar(t, c)
	esperar(t, r, Sucesso, "")
	if resp2, prio2, prazo2 := m.triagem(t); resp2 != m.bia || prio2 != "alta" || !prazo2.Time.Equal(prazo.Time) || r.Escolhido.Valid {
		t.Fatalf("segunda triagem mexeu no preenchido: %v %s %v", resp2, prio2, prazo2)
	}
}

// Rodízio: o próximo depois do último que a regra escolheu, lido da execução anterior; sem candidato ativo, pulada.
func TestTriarRodizioESemCandidato(t *testing.T) {
	m := novaMesa(t)
	ctx := m.contexto(t)
	m.sql(t, `INSERT INTO regras_automacao (tenant_id, id, nome, gatilho, acoes) VALUES ($1, $2, 'Triar', 'lead.recebido', '[]')`,
		m.tenant, ctx.RegraID)
	m.sql(t, `INSERT INTO execucoes_automacao (tenant_id, regra_id, chave_evento, alvo_tipo, tarefa_id, fonte, resultado, acoes)
		VALUES ($1, $2, 'antes', 'tarefa', $3, 'pessoa', 'sucesso', jsonb_build_array(jsonb_build_object('tipo', 'triar', 'status', 'sucesso', 'escolhidoId', $4::uuid)))`,
		m.tenant, ctx.RegraID, m.tarefa, m.ana)
	c := Config{Tipo: Triar, Candidatos: []pgtype.UUID{m.ana, m.saiu, m.bia}, Criterio: tarefa.CriterioRodizio}
	r := m.rodarNa(t, ctx, c)
	if resp, _, _ := m.triagem(t); r.Status != Sucesso || resp != m.bia {
		t.Fatalf("rodízio = %+v %v, quero bia (depois da ana, pulando quem saiu)", r, resp)
	}
	m.sql(t, `DELETE FROM tarefas_responsaveis WHERE tarefa_id = $1`, m.tarefa)
	m.sql(t, `UPDATE tarefas SET responsavel_id = NULL WHERE id = $1`, m.tarefa)
	esperar(t, m.rodar(t, Config{Tipo: Triar, Candidatos: []pgtype.UUID{m.saiu}, Criterio: tarefa.CriterioRodizio}), Pulada, MotivoSemCandidato)
}

// Ao salvar: candidato fora do escritório e critério desconhecido são recusados.
func TestValidarTriagem(t *testing.T) {
	m := novaMesa(t)
	outro := novaMesa(t)
	casos := []Config{
		{Tipo: Triar, Candidatos: []pgtype.UUID{outro.ana}, Criterio: tarefa.CriterioRodizio},
		{Tipo: Triar, Candidatos: []pgtype.UUID{m.ana}, Criterio: "sorteio"},
		{Tipo: Triar, Candidatos: []pgtype.UUID{m.ana}, Criterio: tarefa.CriterioRodizio, PrazoDiasUteis: new(61)},
		{Tipo: Triar, Candidatos: []pgtype.UUID{m.ana}, Criterio: tarefa.CriterioRodizio, PrazoDiasUteis: new(0)},
		{Tipo: Triar, Criterio: tarefa.CriterioRodizio},
	}
	for i, c := range casos {
		if err := m.ex.Validar(t.Context(), m.tenant, c); err == nil {
			t.Fatalf("caso %d passou na validação", i)
		}
	}
	if err := m.ex.Validar(t.Context(), m.tenant, Config{Tipo: Triar, Candidatos: []pgtype.UUID{m.ana}, Criterio: tarefa.CriterioMenosCarga}); err != nil {
		t.Fatal(err)
	}
}

// rodarNa é o rodar com o contexto dado (a regra e a execução do teste).
func (m mesa) rodarNa(t *testing.T, ctx Contexto, c Config) Resultado {
	t.Helper()
	ctx.AlvoTipo, ctx.TarefaID, ctx.ConversaID, ctx.ContatoID = gatilho.AlvoTarefa, m.tarefa, pgtype.UUID{}, pgtype.UUID{}
	r, err := m.ex.Executar(gatilho.PorRegra(t.Context()), ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
