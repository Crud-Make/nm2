package agente

import (
	"os"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/Crud-Make/nm2/api/internal/agente/analise"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/financas"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Spec 057: as ferramentas dos agentes da equipe, por domínio, e a autonomia de cada uma no contrato.
var daEquipe = map[string][]ia.Ferramenta{
	"financeiro": financas.Ferramentas,
	"analise":    analise.Ferramentas,
	"tarefas":    tarefas.FerramentasDaConversa,
	"calculos":   processos.FerramentasDeCalculo, // no Processos da equipe (spec 094)
}

var autonomiaNaEquipe = map[string]string{tarefas.CriarTarefaPelaConversa.Nome: "com-aprovacao",
	processos.AnexarCalculoAoProcesso.Nome: "com-aprovacao"}

type xAgente struct{ Ferramenta, Autonomia, Descricao string }

// xAgentesDoContrato lê o x-agente de cada rota do contrato, pelo nome da ferramenta.
func xAgentesDoContrato(t *testing.T) map[string]xAgente {
	t.Helper()
	bruto, err := os.ReadFile("../../../contrato/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(bruto, &doc); err != nil {
		t.Fatal(err)
	}
	doContrato := map[string]xAgente{}
	for _, itens := range doc.Paths {
		for _, no := range itens {
			var op struct {
				Agente yaml.Node `yaml:"x-agente"`
			}
			if no.Kind != yaml.MappingNode || no.Decode(&op) != nil || op.Agente.Kind != yaml.MappingNode {
				continue
			}
			var x xAgente
			if err := op.Agente.Decode(&x); err != nil {
				t.Fatal(err)
			}
			doContrato[x.Ferramenta] = x
		}
	}
	return doContrato
}

// Decisão 007 (spec 057): cada ferramenta da equipe é o x-agente da rota de origem, com nome, descrição e autonomia.
func TestFerramentasDaEquipe_BatemComOContrato(t *testing.T) {
	doContrato := xAgentesDoContrato(t)
	total := 0
	for dominio, fs := range daEquipe {
		for _, f := range fs {
			total++
			x, ok := doContrato[f.Nome]
			autonomia := autonomiaNaEquipe[f.Nome]
			if autonomia == "" {
				autonomia = "executar"
			}
			if !ok || x.Descricao != f.Descricao || x.Autonomia != autonomia {
				t.Errorf("%s/%s: contrato = %+v, agente = %q (%s)", dominio, f.Nome, x, f.Descricao, autonomia)
			}
			if f.Nivel > equipe.TetoPadrao && !strings.Contains(f.Descricao, "cartão") {
				t.Errorf("%s/%s só grava depois do aceite (spec 092), e a descrição não diz: %q", dominio, f.Nome, f.Descricao)
			}
		}
	}
	if total != 22 {
		t.Errorf("a equipe tem %d ferramentas; a tabela da spec 057 tem 8, mais ler_resumo_do_dia, ler_consumo_da_ia, listar_notas_do_mes, atribuir_responsavel, criar_prazo (084) e ver_painel_semana (088) e ler_bom_dia (093), mais as cinco dos cálculos (094), vincular_tarefa_a_pasta (100) e consultar_honorarios (114)", total)
	}
}

// Spec 057: nenhuma ferramenta da equipe está no Turno do atendimento, e nenhuma do Turno está na equipe; nenhum
// domínio da equipe divide ferramenta com outro.
func TestFerramentasDaEquipe_ForaDoTurno(t *testing.T) {
	visto := map[string]string{}
	for dominio, fs := range daEquipe {
		for _, f := range fs {
			if slices.Contains(permitidasNoTurno, f.Nome) {
				t.Errorf("%s/%s está na lista do Turno", dominio, f.Nome)
			}
			if outro, ok := visto[f.Nome]; ok {
				t.Errorf("%s está em %s e em %s", f.Nome, outro, dominio)
			}
			visto[f.Nome] = dominio
		}
	}
	for _, f := range ferramentasConhecidas {
		if d, ok := visto[f.Nome]; ok {
			t.Errorf("a ferramenta %s do Turno está no agente %s da equipe", f.Nome, d)
		}
	}
}
