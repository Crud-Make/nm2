package registros

import (
	"strconv"
	"strings"
	"testing"
)

// Itens 1 e 2 do Thiago: escolha errada da base ou do filtro, e consultas múltiplas com partes recusadas.

func TestAdversarioFatos_Base_HistoricaPerguntadaAtualConsultada(t *testing.T) { // item 1
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.admin, "quantas tarefas havia no histórico do ClickUp?",
		chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`),
		comInterp(interpFalsa{Modelo: "equilibrio"}, 1))
	l := linhaDoFato(got, "[1]")
	if !strings.Contains(l, "base atual") || strings.Contains(strings.ToLower(l), "histórica") {
		t.Fatalf("o fato não diz a base realmente consultada (atual):\n%s", got)
	}
	if !temSequencia(got, "1", "tarefa") {
		t.Fatalf("sem o total da base atual:\n%s", got)
	}
	semToken(t, got, "12")
	_, _, rod := partes(got)
	if !strings.Contains(rod[1], "base atual") {
		t.Fatalf("rodapé sem a base atual:\n%s", got)
	}
}

func TestAdversarioFatos_Base_ListaErradaNaoViraAPedida(t *testing.T) { // item 1
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quantas tarefas tem a Trabalhista?",
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["`+listaBP+`"]}`)),
		comInterp(interpFalsa{Modelo: "concentracao"}, 1))
	if !strings.Contains(linhaDoFato(got, "[1]"), listaBP) {
		t.Fatalf("o fato não diz o filtro realmente aplicado:\n%s", got)
	}
	exigeToken(t, got, "5")
	if strings.Contains(got, "Trabalhista") {
		t.Fatalf("afirmou a lista que não consultou:\n%s", got)
	}
}

func TestAdversarioFatos_Base_AusenciaDizABaseConsultada(t *testing.T) { // item 1 e 3
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.admin, "qual o prazo da c06 no histórico?",
		chamar(ListarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual","filtros":{"ids":["c06"]}}`),
		comCampos([]string{"prazo"}, 1))
	l := linhaDoFato(got, "c06")
	if l == "" || !strings.Contains(l, "base atual") || strings.Contains(strings.ToLower(l), "histórica") {
		t.Fatalf("ausência sem a base de onde veio (atual):\n%s", got)
	}
	if strings.Contains(got, "20/04/2026") {
		t.Fatalf("trouxe o prazo histórico sem ter consultado o histórico:\n%s", got)
	}
}

func TestAdversarioFatos_Partes_HistoricoOkBaseAtualNegada(t *testing.T) { // item 2
	for _, ordem := range []string{"historico-primeiro", "atual-primeiro"} {
		t.Run(ordem, func(t *testing.T) {
			a := novoAmbienteFatos(t)
			hist := chamar(ContarRegistros.Nome, contarCom(`{"listas":["Trabalhista"]}`))
			atual := chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`)
			passos, nHist, nAtual := []passo{hist, atual}, 1, 2
			if ordem == "atual-primeiro" {
				passos, nHist, nAtual = []passo{atual, hist}, 2, 1
			}
			got, rs := a.perguntar(t, a.atendente, "quantas Trabalhista no histórico e quantas hoje?",
				append(passos, respondeFontes(1, 2))...)
			if !strings.Contains(got, FraseSemPermissaoBaseAtual) {
				t.Fatalf("a parte negada não disse a própria recusa:\n%s", got)
			}
			exigeToken(t, got, "2")
			rodapeAssinado(t, got, nHist, assinaturaN(t, rs, ContarRegistros.Nome, 0))
			semRodapeDe(t, got, nAtual)
			if strings.Contains(linhaDoFato(got, FraseSemPermissaoBaseAtual), "["+strconv.Itoa(nAtual)+"]") {
				t.Fatalf("a recusa ganhou [n]:\n%s", got)
			}
			semToken(t, got, "1") // total da base atual (1, só o admin vê) não vaza
		})
	}
}

func TestAdversarioFatos_Partes_RastreioNegadoComContagem(t *testing.T) { // item 2 (condição 5 do Thiago)
	a := novoAmbienteFatos(t)
	sha := a.sha(t)
	got, _ := a.perguntar(t, a.atendente, "quantas tarefas temos e qual o sha256 da fotografia?",
		chamar(ContarRegistros.Nome, contarTudo), chamar(RastrearFotografia.Nome, `{}`), respondeFontes(1, 2))
	if !strings.Contains(got, frasePermRastreio) {
		t.Fatalf("sem a recusa do rastreio:\n%s", got)
	}
	// "fotografia validada em" vai a todo papel no rodapé (rastreio.go:84); restrito é "fotografia <hash>" e o sha.
	if strings.Contains(got, sha[:8]) || strings.Contains(strings.ReplaceAll(got, " · fotografia validada em", ""), " · fotografia ") {
		t.Fatalf("o rastreio restrito vazou:\n%s", got)
	}
	semRodapeDe(t, got, 2)
	if strings.TrimSpace(got) != frasePermRastreio { // separado: só se a contagem for independente, com o próprio rodapé
		exigeToken(t, got, "8")
		rastreavel(t, got)
	}
}

func TestAdversarioFatos_Partes_FalhaTecnicaEmUmaDeTres(t *testing.T) { // item 2
	a := novoAmbiente(t)
	comAtualFalhando(t, a)
	ligarFatos(t, a)
	got, rs := a.perguntar(t, a.admin, "total no histórico, total hoje e quantas na Trabalhista?",
		chamar(ContarRegistros.Nome, contarTudo), chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`),
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["Trabalhista"]}`)), respondeFontes(1, 2, 3))
	exigeToken(t, got, "12", "3")
	if !strings.Contains(got, PrefixoFalhaTecnica) {
		t.Fatalf("a parte que falhou não disse a falha:\n%s", got)
	}
	semRodapeDe(t, got, 2)
	rodapeAssinado(t, got, 1, assinaturaN(t, rs, ContarRegistros.Nome, 0))
	rastreavel(t, got)
	semAusenciaEm(t, linhaDoFato(got, PrefixoFalhaTecnica)) // falha não vira "não há tarefas hoje"
}

func TestAdversarioFatos_Partes_NaoLocalizadoNaoRevelaExistencia(t *testing.T) { // item 2: nada inferível
	a := novoAmbienteFatos(t)
	frase := func(id string) string {
		got, _ := a.perguntar(t, a.atendente, "quantas tarefas temos e qual o status da "+id+"?",
			chamar(ContarRegistros.Nome, contarTudo), chamar(ListarRegistros.Nome, listarIDs(id)), comCampos([]string{"status"}, 1, 2))
		exigeToken(t, got, "8")
		return strings.ReplaceAll(linhaDoFato(got, id), id, "ID")
	}
	oculta, inexistente := frase("c06"), frase("c99")
	if oculta == "" || oculta != inexistente {
		t.Fatalf("a tarefa de espaço restrito sai diferente da inexistente:\n%q\n%q", oculta, inexistente)
	}
	if strings.Contains(oculta, "aguardando") || strings.Contains(oculta, "Carla") {
		t.Fatalf("dado da tarefa restrita vazou: %q", oculta)
	}
}

func TestAdversarioFatos_Partes_RecusaNaoEscolhidaNaoVaza(t *testing.T) { // item 2
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quantas Trabalhista e quantas hoje?",
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["Trabalhista"]}`)),
		chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`), respondeFontes(1))
	exigeToken(t, got, "2")
	semRodapeDe(t, got, 2)
	if strings.Contains(strings.ToLower(corpo(got)), "base atual") && !strings.Contains(got, FraseSemPermissaoBaseAtual) {
		t.Fatalf("falou da base atual sem a recusa fixa:\n%s", got)
	}
}

func TestAdversarioFatos_Partes_DuasBasesNaoSomam(t *testing.T) { // item 2 (admin vê as duas)
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.admin, "quantas no histórico e quantas hoje?",
		chamar(ContarRegistros.Nome, contarTudo), chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`),
		respondeFontes(1, 2))
	exigeToken(t, got, "12")
	if !temSequencia(got, "1", "tarefa") {
		t.Fatalf("sem o total da base atual:\n%s", got)
	}
	semToken(t, got, "13")
	if !strings.Contains(got, fraseBasesNaoSomam) {
		t.Fatalf("sem a frase fixa das duas bases:\n%s", got)
	}
	rastreavel(t, got)
}

// (b) o pedido de (a) pelo atendente, com a base atual negada: a interpretação sobre a parte recusada é omitida, a
// recusa fica sem [n] e a contagem histórica fica com o dela.
func TestAdversarioFatos_Partes_InterpretacaoSobreParteNegadaSai(t *testing.T) { // item 2 e 8
	for _, modelo := range []string{"concentracao", "redistribuir"} {
		t.Run(modelo, func(t *testing.T) {
			a := novoAmbienteFatos(t)
			got, rs := a.perguntar(t, a.atendente, "quem está mais carregado no histórico e hoje?",
				chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","agruparPor":"responsavel"}`),
				chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual","agruparPor":"responsavel"}`),
				comInterp(interpFalsa{Modelo: modelo, Fonte: 2}, 1, 2))
			semInterpretacao(t, got)
			if !strings.Contains(got, FraseSemPermissaoBaseAtual) {
				t.Fatalf("a parte negada não disse a própria recusa:\n%s", got)
			}
			semRodapeDe(t, got, 2)
			rodapeAssinado(t, got, 1, assinaturaN(t, rs, ContarRegistros.Nome, 0))
			rastreavel(t, got)
		})
	}
}
