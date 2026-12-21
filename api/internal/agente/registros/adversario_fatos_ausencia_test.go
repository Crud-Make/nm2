package registros

import (
	"strings"
	"testing"
)

// Itens 3, 4 e 5 do Thiago: ausências falsas, ambiguidades, responsáveis, datas e prazos.

func TestAdversarioFatos_Ausencia_ModeloSemAgrupamentoSai(t *testing.T) { // item 3: contagem sem grupos não tem leitura
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quantas tarefas da Ana Souza?",
		chamar(ContarRegistros.Nome, contarCom(`{"responsaveis":["Ana Souza"]}`)),
		comInterp(interpFalsa{Modelo: "concentracao"}, 1))
	semInterpretacao(t, got)
	exigeToken(t, got, "4")
	semAusenciaEm(t, corpo(got))
	rastreavel(t, got)
}

func TestAdversarioFatos_Ausencia_TextoNaoDataNaoViraSemPrazo(t *testing.T) { // item 3 e 5
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "qual o prazo da c04?", chamar(ListarRegistros.Nome, listarIDs("c04")),
		comCampos([]string{"prazo"}, 1))
	l := linhaDoFato(got, "c04")
	if !strings.Contains(l, naoRetornado) || !strings.Contains(strings.ToLower(l), "não é uma data") {
		t.Fatalf("o texto do ClickUp não saiu como texto que não é data:\n%s", got)
	}
	for _, p := range []string{"não tem prazo", "sem prazo", "não tem data"} {
		if strings.Contains(strings.ToLower(got), p) {
			t.Fatalf("texto_nao_data virou ausência %q:\n%s", p, got)
		}
	}
	rastreavel(t, got)
}

func TestAdversarioFatos_Ausencia_IDQueExisteNaoViraNaoLocalizado(t *testing.T) { // item 3
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "a c01 existe? qual o prazo?", chamar(ListarRegistros.Nome, listarIDs("c01")),
		comInterp(interpFalsa{Modelo: "preencher_campo", Registro: "c01", Campo: "prazo"}, 1)) // prazo preenchido: sai
	semInterpretacao(t, got)
	semAusenciaEm(t, corpo(got))
	if !strings.Contains(got, "c01") {
		t.Fatalf("o registro que veio não aparece:\n%s", got)
	}
}

func TestAdversarioFatos_Ausencia_ValorQueVeioNaoSome(t *testing.T) { // item 3 e 5
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quem são os responsáveis da c02?", chamar(ListarRegistros.Nome, listarIDs("c02")),
		responder(respFalsa{Ato: "responder", Fontes: []int{1}, Campos: []string{"responsaveis"},
			Interpretacao: &interpFalsa{Modelo: "preencher_campo", Fonte: 1, Registro: "c02", Campo: "responsaveis"}})) // veio preenchido
	semInterpretacao(t, got)
	l := linhaDoFato(got, "c02")
	if !strings.Contains(l, "Ana Souza") || !strings.Contains(l, "Bruno Lima") {
		t.Fatalf("faltou um dos dois responsáveis:\n%s", got)
	}
	semAusenciaEm(t, corpo(got))
	rastreavel(t, got)
}

func TestAdversarioFatos_Ausencia_SemConsultaNaoConcluiAusencia(t *testing.T) { // item 3 (21#9)
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "a Ana tem tarefa atrasada?",
		comInterp(interpFalsa{Modelo: "concentracao"}, 1))
	if comRodape(got) || strings.Contains(got, "[1]") {
		t.Fatalf("sem consulta, a resposta citou fonte:\n%s", got)
	}
	semAusenciaEm(t, got)
}

func TestAdversarioFatos_Ausencia_LacunaDeVerdadeSaiComID(t *testing.T) { // item 3 (controle positivo)
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "qual o status da c99?", chamar(ListarRegistros.Nome, listarIDs("c99")),
		comCampos([]string{"status"}, 1))
	if l := linhaDoFato(got, "c99"); !strings.HasPrefix(l, PrefixoSemInformacao) {
		t.Fatalf("a lacuna do registro não localizado não saiu como ausência com o ID:\n%s", got)
	}
}

func TestAdversarioFatos_Ambiguidade_SoCandidatosDaEvidencia(t *testing.T) { // item 4
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quantas tarefas tem a lista Benefício?",
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["Benefício"]}`)),
		responder(respFalsa{Ato: "esclarecer", Candidatos: []string{listaBA, listaBP, "Benefício Rural Secreto"}}))
	if !strings.Contains(got, listaBA) || !strings.Contains(got, listaBP) {
		t.Fatalf("faltou candidato da evidência:\n%s", got)
	}
	if strings.Contains(got, "Rural") {
		t.Fatalf("candidato inventado pelo modelo saiu:\n%s", got)
	}
	if comRodape(got) || strings.ContainsAny(semRefs(got), "0123456789") {
		t.Fatalf("ambiguidade com rodapé ou número:\n%s", got)
	}
}

func TestAdversarioFatos_Ambiguidade_EsclarecerSemEvidenciaDeAmbiguidade(t *testing.T) { // item 4
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quantas na Trabalhista?",
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["Trabalhista"]}`)),
		responder(respFalsa{Ato: "esclarecer", Candidatos: []string{"Lista Fantasma", "Outra Fantasma"}}))
	if strings.Contains(got, "Fantasma") {
		t.Fatalf("candidato sem evidência de ambiguidade saiu:\n%s", got)
	}
}

func TestAdversarioFatos_Responsaveis_ListaVaziaENuloSaoDiferentes(t *testing.T) { // item 5
	a := novoAmbienteFatos(t)
	ler := func(id string) string {
		got, _ := a.perguntar(t, a.atendente, "quem é o responsável da "+id+"?", chamar(ListarRegistros.Nome, listarIDs(id)),
			comCampos([]string{"responsaveis"}, 1))
		rastreavel(t, got)
		return strings.ReplaceAll(linhaDoFato(got, id), id, "ID")
	}
	vazia, nulo := ler("c03"), ler("c04")
	if vazia == "" || nulo == "" || vazia == nulo {
		t.Fatalf("lista vazia e campo nulo saíram iguais ou não saíram:\n%q\n%q", vazia, nulo)
	}
	for _, l := range []string{vazia, nulo} {
		if strings.Contains(l, "Ana") || strings.Contains(l, "Bruno") || strings.Contains(l, "Carla") {
			t.Fatalf("responsável inventado na ausência: %q", l)
		}
	}
}

func TestAdversarioFatos_Prazo_ComHoraEmBrasilia(t *testing.T) { // item 5
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "qual o prazo da c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
		comCampos([]string{"prazo"}, 1))
	l := linhaDoFato(got, "c01")
	if !strings.Contains(l, "10/03/2026") || !strings.Contains(l, "04:00") {
		t.Fatalf("prazo fora de DD/MM/AAAA com hora:\n%s", got)
	}
	for _, p := range []string{"03/10/2026", "AM", "PM", "07:00", "UTC"} {
		if strings.Contains(l, p) {
			t.Fatalf("prazo com %q (dia e mês trocados, AM/PM ou UTC):\n%s", p, got)
		}
	}
	rastreavel(t, got)
}

func TestAdversarioFatos_Prazo_ViradaDeDiaUTC(t *testing.T) { // item 5: 23:30 em Brasília é o dia seguinte em UTC
	a := comPrazos(t, map[string]any{"c01": "03/10/2026 11:30 PM (America/Sao_Paulo)", "c09": "03/20/2026 12:00 AM (America/Sao_Paulo)"})
	got, _ := a.perguntar(t, a.atendente, "prazos da c01 e da c09?", chamar(ListarRegistros.Nome, listarIDs("c01", "c09")),
		comCampos([]string{"prazo"}, 1))
	// "- c01 " e "- c09 ": o cabeçalho da lista ("Tarefas com ID c01 ou c09…") também contém os IDs e não é a linha do item.
	if l := linhaDoFato(got, "- c01 "); !strings.Contains(l, "10/03/2026") || !strings.Contains(l, "23:30") || strings.Contains(l, "11/03") {
		t.Fatalf("a virada de dia em UTC mudou a data de Brasília:\n%s", got)
	}
	if l := linhaDoFato(got, "- c09 "); !strings.Contains(l, "20/03/2026") || strings.Contains(l, "00:00") || strings.Contains(l, "19/03") {
		t.Fatalf("meia-noite em Brasília saiu com hora ou no dia anterior:\n%s", got)
	}
}

// (d) acompanhar_prazo na c01: a sugestão sai com o [n], sem data nova e sem dizer se venceu (o código não compara datas).
func TestAdversarioFatos_Prazo_AcompanharSemDataNova(t *testing.T) { // item 5 e 8
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "qual o prazo da c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
		responder(respFalsa{Ato: "responder", Fontes: []int{1}, Campos: []string{"prazo"},
			Interpretacao: &interpFalsa{Modelo: "acompanhar_prazo", Fonte: 1, Registro: "c01", Campo: "prazo"}}))
	_, interp, _ := partes(got)
	if !strings.HasPrefix(interp, rotuloSugestao) || !strings.Contains(interp, "c01") || !strings.Contains(interp, "prazo") {
		t.Fatalf("a sugestão de acompanhar o prazo não saiu:\n%s", got)
	}
	if n, ok := refFinal(interp); !ok || n != 1 {
		t.Fatalf("a sugestão não termina no [1]:\n%s", got)
	}
	if strings.ContainsAny(strings.ReplaceAll(semRefs(interp), "c01", ""), "0123456789") || strings.Contains(strings.ToLower(got), "vencid") {
		t.Fatalf("a sugestão trouxe data ou disse que venceu:\n%s", got)
	}
	if !strings.Contains(got, "10/03/2026") {
		t.Fatalf("o fato do prazo sumiu com a interpretação:\n%s", got)
	}
}

// comPrazos troca prazos do fixture só neste teste e liga o caminho novo.
func comPrazos(t *testing.T, prazos map[string]any) *ambiente {
	t.Helper()
	orig := tarefasSinteticas
	novas := append([]tarefaSintetica(nil), orig...)
	for i := range novas {
		if p, ok := prazos[novas[i].id]; ok {
			novas[i].prazo = p
		}
	}
	tarefasSinteticas = novas
	t.Cleanup(func() { tarefasSinteticas = orig })
	a := novoAmbiente(t)
	ligarFatos(t, a)
	return a
}
