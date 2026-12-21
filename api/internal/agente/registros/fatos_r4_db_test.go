package registros

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Rodada 4 (contrato P2-R4, seção B): as falhas reais refeitas no banco de teste.

func responderBruto(r map[string]any) passo {
	b, _ := json.Marshal(r)
	return func([]ia.Resultado) ia.Resposta {
		return ia.Resposta{Chamadas: []ia.Chamada{{ID: ferramentaResponder, Nome: ferramentaResponder, Entrada: b}}}
	}
}

const valoresHistR4 = `{"entidade":"clickup_tarefa","base":"historico"}`

// 45#45: o aviso do acervo vai para a fonte escolhida [2], não para os valores [1] que não aparecem.
func TestFatosR4_AcervoNaFonteEscolhida(t *testing.T) {
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.admin, "quantas tarefas da Trabalhista falam do contrato?",
		chamar(ValoresDosFiltros.Nome, valoresHistR4),
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["`+listaTrab+`"]}`)),
		responderBruto(map[string]any{"ato": "responder", "fontes": []int{2}, "acervo": true}))
	if !strings.Contains(got, strings.TrimSuffix(FraseAcervo, ".")+" [2]") {
		t.Fatalf("o aviso do acervo não saiu com o [2]:\n%s", got)
	}
	rastreavel(t, got)
}

// R3#1: lista por ID nas duas bases, fonte 2 e só campo que não resolve: só a identificação, a frase neutra com [2]
// e nenhuma data.
func TestFatosR4_CampoNaoResolvidoSoIdentificacao(t *testing.T) {
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.admin, "qual a comarca da c07 hoje no NM e no histórico?",
		chamar(ListarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual","filtros":{"ids":["c07"]}}`),
		chamar(ListarRegistros.Nome, porIDs(`"c07"`)),
		comCampos([]string{"comarca"}, 2))
	if l := linhaDoFato(got, "Localizei a tarefa c07"); !strings.HasSuffix(l, "[2].") || !strings.Contains(l, "“Revisão 2024 do contrato”") {
		t.Fatalf("sem a identificação da c07 com o [2]:\n%s", got)
	}
	if !strings.Contains(got, fraseNeutra()+" [2]") {
		t.Fatalf("a frase neutra não saiu com o [2]:\n%s", got)
	}
	for _, proibido := range []string{"/2026", "Ana Souza", "Jurídico", "em andamento"} {
		if strings.Contains(corpo(got), proibido) {
			t.Fatalf("a ficha saiu (%q) com campo não resolvido:\n%s", proibido, got)
		}
	}
	semFalta(t, got, "comarca")
}

// R3#5: o atendente pede as duas bases; a atual é recusada, a histórica dá total 0. O ato recusar com a fonte 1 não
// apaga a parte histórica: saem a frase de permissão e a de não localizado com o [2].
func TestFatosR4_RecusarNaoApagaHistorico(t *testing.T) {
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "qual o prazo da c06 hoje no NM e no histórico?",
		chamar(ListarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual","filtros":{"ids":["c06"]}}`),
		chamar(ListarRegistros.Nome, porIDs(`"c06"`)),
		responder(respFalsa{Ato: "recusar", Fontes: []int{1}}))
	if !strings.Contains(got, FraseSemPermissaoBaseAtual) {
		t.Fatalf("sem a frase de permissão da base atual:\n%s", got)
	}
	if l := linhaDoFato(got, "c06"); !strings.Contains(l, "não foi localizada") || !strings.Contains(l, "[2]") {
		t.Fatalf("sem o não localizado da histórica com o [2]:\n%s", got)
	}
	semToken(t, got, "20/04/2026", "Carla")
	semRodapeDe(t, got, 1)
}

// B3: a base vem do código pela pergunta; o rodapé mostra a base real.
func TestFatosR4_BasePeloCodigo(t *testing.T) {
	contarAtual := `{"entidade":"clickup_tarefa","base":"atual"}`
	contarHist := `{"entidade":"clickup_tarefa","base":"historico"}`
	casos := []struct {
		nome, pergunta string
		atendente      bool
		passos         []passo
		rodape         map[int]string
		total          string
	}{
		{"sem sinal de atual vai para a histórica", "quantas tarefas temos no ClickUp?", false,
			[]passo{chamar(ContarRegistros.Nome, contarAtual), respondeFontes(1)}, map[int]string{1: "base histórica"}, "12"},
		{"hoje no NM mantém a atual", "quantas tarefas temos hoje no NM?", false,
			[]passo{chamar(ContarRegistros.Nome, contarAtual), respondeFontes(1)}, map[int]string{1: "base atual"}, "1"},
		{"fotografia com o NM hoje mantém as duas", "compare a fotografia com o NM hoje", false,
			[]passo{chamar(ContarRegistros.Nome, contarHist), chamar(ContarRegistros.Nome, contarAtual), respondeFontes(1, 2)},
			map[int]string{1: "base histórica", 2: "base atual"}, "12"},
		{"atendente sem sinal vai para a histórica", "quantas tarefas temos no ClickUp?", true,
			[]passo{chamar(ContarRegistros.Nome, contarAtual), respondeFontes(1)}, map[int]string{1: "base histórica"}, "8"},
		{"atendente com sinal de atual nunca vira atual pelo código", "quantas tarefas temos hoje no NM?", true,
			[]passo{chamar(ContarRegistros.Nome, contarHist), respondeFontes(1)}, map[int]string{1: "base histórica"}, "8"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoAmbienteFatos(t)
			quem := a.admin
			if c.atendente {
				quem = a.atendente
			}
			got, _ := a.perguntar(t, quem, c.pergunta, c.passos...)
			_, _, rod := partes(got)
			for n, base := range c.rodape {
				if !strings.Contains(rod[n], base) {
					t.Fatalf("rodapé [%d] sem %q:\n%s", n, base, got)
				}
			}
			if len(c.rodape) == 1 && strings.Contains(got, "base atual") != (c.rodape[1] == "base atual") {
				t.Fatalf("base trocada além do pedido:\n%s", got)
			}
			exigeToken(t, got, c.total)
		})
	}
}

// B3: "hoje no ClickUp" é ambíguo: a frase fixa de esclarecimento, sem consulta, sem fato nem [n].
func TestFatosR4_BaseAmbiguaEsclarece(t *testing.T) {
	a := novoAmbienteFatos(t)
	got, rs := a.perguntar(t, a.admin, "quantas tarefas temos hoje no ClickUp?",
		chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`), respondeFontes(1))
	if got != FraseBaseAmbigua {
		t.Fatalf("sem a frase de esclarecimento: %q", got)
	}
	for _, r := range rs {
		if r.Ferramenta != ferramentaResponder || r.Motivo != "base_ambigua" {
			t.Fatalf("houve consulta ou anotação inesperada: %+v", r)
		}
	}
}

func TestFatosR4_SinalDeBase(t *testing.T) {
	casos := map[string]sinalDeBase{
		"quantas tarefas temos no ClickUp?":                   {},
		"qual o prazo da c07?":                                {},
		"quantas tarefas temos hoje no NM?":                   {atual: true},
		"quantas tarefas temos hoje no ClickUp?":              {atual: true, ambigua: true},
		"compare a fotografia com o NM hoje":                  {atual: true},
		"e na base atual do ClickUp?":                         {atual: true},
		"hoje, no histórico do ClickUp, quantas havia?":       {atual: true},
		"quantas havia antes da migração, agora, no ClickUp?": {atual: true},
	}
	for p, quer := range casos {
		if got := sinalDe(p); got != quer {
			t.Errorf("%q: %+v, quer %+v", p, got, quer)
		}
	}
}

// Auditoria 6, M1: a chave "Base" (o json casa sem diferenciar maiúsculas) também vai para a histórica.
func TestComBasePadrao_ChaveEmQualquerGrafia(t *testing.T) {
	for _, entrada := range []string{`{"entidade":"clickup_tarefa","Base":"atual"}`, `{"entidade":"clickup_tarefa","BASE":"atual"}`,
		`{"entidade":"clickup_tarefa","base":"atual","Base":"atual"}`} {
		c, trocou := comBasePadrao(ia.Chamada{Nome: ContarRegistros.Nome, Entrada: json.RawMessage(entrada)}, sinalDeBase{})
		if !trocou || strings.Contains(strings.ToLower(string(c.Entrada)), `"atual"`) {
			t.Fatalf("%s: não foi para a histórica: %s", entrada, c.Entrada)
		}
	}
}
