package registros

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/historico"
)

func TestIntegrado_AmbiguaPerguntaQualNaoChuta(t *testing.T) {
	a := novoAmbiente(t)
	pergunta := fmt.Sprintf("Encontrei duas listas parecidas: %s e %s. Qual delas você quis?", listaBP, listaBA)
	got, rs := a.perguntar(t, a.admin, "quantas tarefas da lista Benefício?",
		chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","filtros":{"listas":["Benefício"]}}`), texto(pergunta))
	mantida(t, got, pergunta)
	if rs[0].Motivo != MotivoFiltroAmbiguo || rs[0].Total != nil {
		t.Fatalf("ambíguo sem número: %+v", rs[0])
	}
	got, rs = a.perguntar(t, a.admin, "quantas tarefas da lista Benefício?",
		chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","filtros":{"listas":["Benefício"]}}`), texto("A lista Benefício tem 7 tarefas."))
	if got != FraseAmbiguo { // ambiguidade não é falha técnica (rodada 2, 45#26)
		t.Fatalf("chute numa lista ambígua passou: %s", got)
	}
	trocada(t, got, rs, FalhaNumero)
}

func TestIntegrado_MistaMandaConteudoAoAcervo(t *testing.T) {
	a := novoAmbiente(t)
	pergunta := "quantas tarefas históricas da lista Trabalhista e o que diz o contrato da cliente Maria Silva?"
	n := a.contar(t, a.admin, historico.Consulta{Filtros: historico.Filtros{Listas: []string{listaTrab}}})
	entrada := `{"entidade":"clickup_tarefa","filtros":{"listas":["Trabalhista"]}}`
	quis := fmt.Sprintf("Há %d tarefas históricas na lista Trabalhista. O que diz o contrato da cliente Maria Silva não está "+
		"na consulta estruturada, que não lê texto: pergunte ao acervo.", n.Total)
	got, _ := a.perguntar(t, a.admin, pergunta, chamar(ContarRegistros.Nome, entrada), texto(quis))
	mantida(t, got, quis)
	inventada := fmt.Sprintf("Há %d tarefas na lista Trabalhista; o contrato da Maria Silva vence em 10/08/2026.", n.Total)
	got, rs := a.perguntar(t, a.admin, pergunta, chamar(ContarRegistros.Nome, entrada), texto(inventada))
	trocada(t, got, rs, FalhaData)
}

func TestIntegrado_ConferenciaTrocaOQueNaoVeio(t *testing.T) {
	a := novoAmbiente(t)
	porResp := `{"entidade":"clickup_tarefa","agruparPor":"responsavel"}`
	listar := `{"entidade":"clickup_tarefa","filtros":{"ids":["c01","c07"]}}`
	casos := []struct {
		nome, entrada, resposta, falha string
	}{
		{"número errado", contarTudo, "São 13 tarefas.", FalhaNumero},
		{"responsável que não existe", porResp, "Por responsável:\n- Ana Souza: 6\n- Diego Ramos: 4", FalhaResponsavel},
		{"prazo inventado", listar, "A tarefa c01 vence em 11/03/2026 e a c07 em 15/03/2026.", FalhaData},
		{"mês inventado", listar, "As duas vencem em abril de 2026.", FalhaData},
	}
	for _, c := range casos {
		got, rs := a.perguntar(t, a.admin, "pergunta de registros", chamar(ContarRegistros.Nome, c.entrada), texto(c.resposta))
		if c.entrada == listar {
			got, rs = a.perguntar(t, a.admin, "pergunta de registros", chamar(ListarRegistros.Nome, c.entrada), texto(c.resposta))
		}
		trocada(t, got, rs, c.falha)
		if strings.Contains(got, c.resposta) || strings.Contains(string(rs[len(rs)-1].Parametros), "Diego") {
			t.Fatalf("%s: o texto do modelo vazou: %s", c.nome, got)
		}
	}
	certa := "1. Tarefa c01 (em andamento), prazo 10/03/2026, com Ana Souza.\n2. Revisão 2024 do contrato (c07), prazo 2026-03-15, " +
		"com Ana Souza. São 2 tarefas, ambas de março de 2026."
	got, _ := a.perguntar(t, a.admin, "pergunta de registros", chamar(ListarRegistros.Nome, listar), texto(certa))
	mantida(t, got, certa)
	montada, _ := a.perguntar(t, a.admin, "x", chamar(ListarRegistros.Nome, listar), texto("São 99."))
	for _, parte := range []string{"Total: 2 registros", "- c01 — Tarefa c01 — em andamento — prazo 10/03/2026", "[1] Total: 2 registros (base histórica)."} {
		if !strings.Contains(montada, parte) {
			t.Fatalf("montada sem %q: %s", parte, montada)
		}
	}
}

func TestIntegrado_SemFerramentaNuncaNumero(t *testing.T) {
	a := novoAmbiente(t)
	// a nova tentativa (repeticao.go) também responde sem consultar: nenhuma terceira volta
	got, rs := a.perguntar(t, a.admin, "quantas tarefas temos no ClickUp?", texto("Vocês têm 40 tarefas."), texto("São 40."))
	if got != FraseFalhaSemConsulta {
		t.Fatalf("resposta sem consulta: %s", got)
	}
	trocada(t, got, rs, FalhaSemConsulta)
}

// Pela ferramenta, com o módulo de verdade: a base atual sem área recusa a equipe sem número, e o chute do modelo
// é trocado; o admin conta (QA da Fase 2 complementar: antes só recusa() era testada direto).
func TestIntegrado_BaseAtualRestritaPelaFerramenta(t *testing.T) {
	a := novoAmbiente(t)
	entrada := `{"entidade":"clickup_tarefa","base":"atual"}`
	got, rs := a.perguntar(t, a.atendente, "quantas tarefas temos hoje?", chamar(ContarRegistros.Nome, entrada),
		texto("Hoje são 3 tarefas."))
	if rs[0].Motivo != MotivoBaseAtualRestrita || rs[0].Total != nil || strings.Contains(got, "3") {
		t.Fatalf("equipe na base atual: %q %+v", got, rs[0])
	}
	_, rs = a.perguntar(t, a.admin, "quantas tarefas temos hoje?", chamar(ContarRegistros.Nome, entrada), texto("Hoje é 1 tarefa."))
	if rs[0].Total == nil || *rs[0].Total != 1 {
		t.Fatalf("admin na base atual: %+v", rs[0])
	}
}
