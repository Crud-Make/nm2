package orquestrador

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

type manualVazio struct{}

func (manualVazio) VerIdentidade(context.Context, pgtype.UUID) (agente.Identidade, error) {
	return agente.Identidade{}, nil
}

func (manualVazio) SalvarIdentidade(context.Context, pgtype.UUID, pgtype.UUID, string) (agente.Identidade, error) {
	return agente.Identidade{}, nil
}

// Spec 116, item 20: na pergunta que caiu no ensino, nas tarefas (spec 117) ou na conversa livre, gravada a memória não sai cartão nenhum, venha ele antes ou
// depois; se a memória não gravou, ou se a pessoa só ensinou, o cartão sai como sempre.
func TestLembrete_NoEnsinoNaoViraCartao(t *testing.T) {
	ajuste := chama(ensino.ProporAjuste.Nome, `{"resumo":"Sala dos fundos","acrescentar":"Atende na sala dos fundos."}`)
	nova := chama(tarefas.CriarTarefaPelaConversa.Nome, `{"descricao":"Atender na sala dos fundos"}`)
	saber, lembrar, leu := chama(ensino.ProporConhecimento.Nome, ensinamento), pedeParaLembrar("x", ""), leuDasFalas("lembrar", passageiro, "")
	for nome, c := range map[string]struct {
		dominio           string
		passos            []iateste.Passo
		cartoes, memorias int
	}{
		"ajuste antes":                  {dominioEnsino, []iateste.Passo{iateste.Chamadas(ajuste, lembrar), leu}, 0, 1},
		"ajuste depois":                 {dominioEnsino, []iateste.Passo{iateste.Chamadas(lembrar), leu, iateste.Chamadas(ajuste)}, 0, 1},
		"ensinamento antes":             {dominioEnsino, []iateste.Passo{iateste.Chamadas(saber, lembrar), leu}, 0, 1},
		"ensinamento depois":            {dominioEnsino, []iateste.Passo{iateste.Chamadas(lembrar), leu, iateste.Chamadas(saber)}, 0, 1},
		"ajuste, nada a lembrar":        {dominioEnsino, []iateste.Passo{iateste.Chamadas(ajuste, lembrar), leuDasFalas("lembrar", " ", "")}, 1, 0},
		"ensina, nada a lembrar":        {dominioEnsino, []iateste.Passo{iateste.Chamadas(saber, lembrar), leuDasFalas("lembrar", " ", "")}, 1, 0},
		"só o ajuste, sem pedido":       {dominioEnsino, []iateste.Passo{iateste.Chamadas(ajuste)}, 1, 0},
		"tarefa antes":                  {dominioTarefas, []iateste.Passo{iateste.Chamadas(nova, lembrar), leu}, 0, 1},
		"tarefa depois":                 {dominioTarefas, []iateste.Passo{iateste.Chamadas(lembrar), leu, iateste.Chamadas(nova)}, 0, 1},
		"tarefa, nada a lembrar":        {dominioTarefas, []iateste.Passo{iateste.Chamadas(nova, lembrar), leuDasFalas("lembrar", " ", "")}, 1, 0},
		"só a tarefa":                   {dominioTarefas, []iateste.Passo{iateste.Chamadas(nova)}, 1, 0},
		"livre, ensinamento antes":      {dominioNenhum, []iateste.Passo{iateste.Chamadas(saber, lembrar), leu}, 0, 1},
		"livre, ensinamento depois":     {dominioNenhum, []iateste.Passo{iateste.Chamadas(lembrar), leu, iateste.Chamadas(saber)}, 0, 1},
		"livre, ensina, nada a lembrar": {dominioNenhum, []iateste.Passo{iateste.Chamadas(saber, lembrar), leuDasFalas("lembrar", " ", "")}, 1, 0},
	} {
		s := novaMemoriaPrivada(t)
		s.promover(t) // só a direção ajusta o manual
		s.modelo = iateste.Novo(append(append([]iateste.Passo{classificou(c.dominio, 0.9)}, c.passos...), iateste.Texto("ok"))...)
		s.n.modelo = s.modelo
		s.comEnsino(t)
		s.n.agentes.Ensino = ensino.New(manualVazio{}, s.modelo).ComBase(s.n.ensinar)
		u := usuario.New(s.pool)
		s.n.agentes.Tarefas = tarefas.NovaConversa(s.pool, tarefa.Donos{Nomes: u.Nomes}, u.Equipe, nil, s.modelo)
		s.perguntar(t, s.e)
		if n := s.contar(t, `SELECT count(*) FROM propostas_agente_interno WHERE tenant_id = $1`, s.e.tenant); n != c.cartoes || s.vivas(t) != c.memorias {
			t.Errorf("%s: cartões = %d, quero %d; memórias = %d, quero %d", nome, n, c.cartoes, s.vivas(t), c.memorias)
		}
		if _, resultado := s.pedido(t, s.e); (resultado.String == resultadoPropos) != (c.cartoes == 1) {
			t.Errorf("%s: resultado = %s", nome, resultado.String)
		}
	}
}
