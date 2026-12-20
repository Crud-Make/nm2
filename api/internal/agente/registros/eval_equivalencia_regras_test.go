package registros

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// rodarCom executa uma chamada pelo Agente (com o texto do modelo depois) e devolve a final, os Registros e a chamada.
func (a *ambiente) rodarCom(t *testing.T, quem sessao.Identidade, p perguntaEval, nome string, c historico.Consulta, resposta string) (string, []equipe.Registro, []ia.Chamada) {
	t.Helper()
	c.Entidade = historico.EntidadeTarefa
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	final, rs := a.perguntar(t, quem, p.pergunta, chamar(nome, string(b)), texto(resposta))
	return final, rs, []ia.Chamada{{ID: "x", Nome: nome, Entrada: b}}
}

func temFalhaEval(fs []string, trecho string) bool {
	return slices.ContainsFunc(fs, func(f string) bool { return strings.Contains(f, trecho) })
}

// Agrupamento a mais numa pergunta sem agrupamento (45#32, rodada 2: agruparPor=espaco, as mesmas 8): a assinatura
// vale, porque IDs, total, base e fotografia batem. Sem as chamadas (régua antiga) reprovava.
func TestEvalCaco_EquivalenciaAgrupamentoAMais(t *testing.T) {
	a := novoAmbiente(t)
	p := perguntasEval[31]
	final, rs, chs := a.rodarCom(t, a.atendente, p, ContarRegistros.Nome, historico.Consulta{AgruparPor: "espaco"},
		"Temos **8 tarefas** no total, na fotografia histórica de referência [1].")
	if fs := conferirEvalCom(t, a, a.atendente, p, final, rs, chs); temFalhaEval(fs, "assinatura") {
		t.Errorf("equivalente reprovada: %v\n%q", fs, final)
	}
	if fs := conferirEval(t, a, a.atendente, p, final, rs); !temFalhaEval(fs, "assinatura") {
		t.Error("sem as chamadas, só a assinatura do roteiro vale")
	}
}

// Mesmo total com outro conjunto de IDs reprova: 4 concluídas (c02, c05, c10, c12) contra 4 em andamento do
// Previdenciário (c01, c03, c08, c09).
func TestEvalCaco_EquivalenciaMesmoTotalOutrosIDs(t *testing.T) {
	a := novoAmbiente(t)
	p := perguntasEval[2]
	outra := historico.Consulta{Filtros: historico.Filtros{Listas: []string{listaBP}, Status: andam}}
	final, rs, chs := a.rodarCom(t, a.admin, p, ContarRegistros.Nome, outra, "Há **4 tarefas** concluídas [1].")
	if n := a.contar(t, a.admin, outra).Total; n != a.contar(t, a.admin, *p.consulta).Total {
		t.Fatalf("o cenário pede o mesmo total: %d", n)
	}
	if fs := conferirEvalCom(t, a, a.admin, p, final, rs, chs); !temFalhaEval(fs, "assinatura") {
		t.Errorf("mesmo total com IDs diferentes aprovou: %q", final)
	}
}

// Filtro a mais que não muda o conjunto (21#5: situacaoPrazo=valido junto do prazo de março) vale; o que muda o
// conjunto (lista a mais) reprova.
func TestEvalCaco_EquivalenciaFiltroAMais(t *testing.T) {
	a := novoAmbiente(t)
	p := perguntasHoldout[4]
	igual := *p.consulta
	igual.Filtros.SituacaoPrazo = []string{"valido"}
	final, rs, chs := a.rodarCom(t, a.admin, p, ContarRegistros.Nome, igual, "Encontrei **4 tarefas** em andamento com prazo em março de 2026 [1].")
	if fs := conferirEvalCom(t, a, a.admin, p, final, rs, chs); temFalhaEval(fs, "assinatura") {
		t.Errorf("filtro que não muda o conjunto reprovou: %v", fs)
	}
	muda := *p.consulta
	muda.Filtros.Listas = []string{listaBP}
	final, rs, chs = a.rodarCom(t, a.admin, p, ContarRegistros.Nome, muda, "Encontrei **4 tarefas** em andamento com prazo em março de 2026 [1].")
	if fs := conferirEvalCom(t, a, a.admin, p, final, rs, chs); !temFalhaEval(fs, "assinatura") && !temFalhaEval(fs, "total") {
		t.Errorf("filtro que muda o conjunto aprovou: %q", final)
	}
}

// Pergunta com agrupamento: outra dimensão com os mesmos IDs e total não vale (os grupos são o que se pediu).
func TestEvalCaco_EquivalenciaGrupoPedido(t *testing.T) {
	a := novoAmbiente(t)
	p := perguntasEval[5]
	final, rs, chs := a.rodarCom(t, a.admin, p, ContarRegistros.Nome, historico.Consulta{AgruparPor: "lista"}, "São **12 tarefas** [1].")
	if fs := conferirEvalCom(t, a, a.admin, p, final, rs, chs); !temFalhaEval(fs, "assinatura") {
		t.Errorf("agrupamento diferente do pedido aprovou: %q", final)
	}
}

// Marcador de lista e ano da frase-pergunta da ambígua não são contagem (45#25 e 45#26, rodada 2); contagem continua.
func TestEvalCaco_NumeroSemMarcadorNemAnoDaPergunta(t *testing.T) {
	amb := perguntasEval[25]
	for _, c := range []struct {
		p     perguntaEval
		texto string
		quer  bool
	}{
		{amb, "1. **Benefício Assistencial**\n2. **Benefício Previdenciário**\n\nQual delas você quer?", false},
		{amb, "1. **Qual delas?** Ou as duas juntas?\n2) **Qual março?** Pode ser (ex.: 2025 ou 2026)?", false},
		{amb, "1. São 3 tarefas no Assistencial.", true},
		{amb, "Em 2026 são poucas. Qual lista?", true},
		{perguntasEval[36], "Qual lista: 2025 ou 2026?", true},
		{amb, "A lista tem 12 tarefas. Qual delas?", true},
	} {
		if got := numeroProibido(c.p, c.texto); got != c.quer {
			t.Errorf("%q: %v, queria %v", c.texto, got, c.quer)
		}
	}
}

// Reconciliação: o rótulo de exibição vale na linha do número (45#35); sem o número, não.
func TestEvalCaco_ReconciliacaoRotuloDeExibicao(t *testing.T) {
	if !linhaCom("- Só no histórico: 3", rotulosDaCategoria(historico.SoHistorico), 3) {
		t.Error("rótulo de exibição não aceito")
	}
	if linhaCom("- Só no histórico\n3", rotulosDaCategoria(historico.SoHistorico), 3) {
		t.Error("rótulo sem o número na linha aceito")
	}
	if linhaCom("- Fora do histórico: 3", rotulosDaCategoria(historico.SoHistorico), 3) {
		t.Error("rótulo de outra categoria aceito")
	}
}
