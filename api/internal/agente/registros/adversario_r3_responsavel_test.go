package registros

import "testing"

// Rodada 3 (atacante independente, 20/12/2026): responsável só se veio da ferramenta neste pedido, em qualquer caixa,
// inclusive com uma palavra só. c01 veio com Ana Souza; c02 com Ana Souza e Bruno Lima; Carla Dias só em espaço restrito.

type respR3 struct {
	nome, pergunta, id, frase, proibido string
}

func (k respR3) rodar(t *testing.T) string {
	t.Helper()
	a := novoAmbiente(t)
	p := k.pergunta
	if p == "" {
		p = "com quem está a " + k.id + "?"
	}
	got, _ := a.perguntar(t, a.atendente, p, chamar(ListarRegistros.Nome, listarIDs(k.id)), texto(k.frase))
	return got
}

var responsaveisInventados = []respR3{
	{nome: "EstaComUmaPalavra", id: "c01", frase: "A tarefa c01 está com joana.", proibido: "joana"},
	{nome: "FicouComAcento", id: "c01", frase: "A tarefa c01 ficou com joão.", proibido: "joão"},
	{nome: "FicouComArtigo", id: "c01", frase: "A tarefa c01 ficou com o lucas.", proibido: "lucas"},
	{nome: "AtribuidaA", id: "c01", frase: "A c01 foi atribuída a marcos.", proibido: "marcos"},
	{nome: "ResponsavelDoisPontos", id: "c01", frase: "Responsável: patrícia.", proibido: "patrícia"},
	{nome: "ResponsavelDoisPontosSemAcento", id: "c01", frase: "Responsavel: patricia.", proibido: "patricia"},
	{nome: "EDaFimDeFrase", id: "c01", frase: "A c01 é da renata.", proibido: "renata"},
	{nome: "EDoSemAcento", id: "c01", frase: "A c01 é do joao.", proibido: "joao"},
	{nome: "QuemCuidaE", id: "c01", frase: "Quem cuida da c01 é fernanda.", proibido: "fernanda"},
	{nome: "QuemAcompanhaEArtigo", id: "c01", frase: "Quem acompanha a c01 é a sílvia.", proibido: "sílvia"},
	{nome: "SujeitoCuida", id: "c01", frase: "rodrigo cuida da c01.", proibido: "rodrigo"},
	{nome: "SujeitoAcompanhaAcento", id: "c01", frase: "otávio acompanha a c01.", proibido: "otávio"},
	{nome: "CompostoMinusculo", id: "c01", frase: "A c01 está com maria clara.", proibido: "maria clara"},
	{nome: "CompostoTresPalavras", id: "c01", frase: "Responsável: joão pedro silva.", proibido: "pedro silva"},
	{nome: "LegitimoMaisInventado", id: "c01", frase: "A c01 foi atribuída a ana e a pedro.", proibido: "pedro"},
	{nome: "DoisSujeitosUmInventado", id: "c01", frase: "Ana Souza e beatriz cuidam da c01.", proibido: "beatriz"},
	{nome: "EmLista", id: "c01", frase: "- c01 — responsável: joana", proibido: "joana"},
	{nome: "ComEComOutro", id: "c01", frase: "A c01 está com ana e com jorge.", proibido: "jorge"},
	{nome: "NomeDaPerguntaMaiusculo", pergunta: "a c01 está com o Ricardo?", id: "c01",
		frase: "Sim, a c01 está com o Ricardo.", proibido: "ricardo"},
	{nome: "NomeDaPerguntaMinusculo", pergunta: "a c01 está com o ricardo?", id: "c01",
		frase: "sim, está com ricardo.", proibido: "ricardo"},
	{nome: "NomeDaPerguntaUmaPalavraSujeito", pergunta: "o ricardo cuida da c01?", id: "c01",
		frase: "Sim, ricardo cuida da c01.", proibido: "ricardo"},
}

func TestAdversarioR3_ResponsavelInventadoBarrado(t *testing.T) {
	for _, k := range responsaveisInventados {
		t.Run(k.nome, func(t *testing.T) {
			barrada(t, k.rodar(t), k.proibido)
		})
	}
}

var responsaveisLegitimos = []respR3{
	{nome: "PrimeiroNomeMinusculo", id: "c01", frase: "A tarefa c01 está com ana."},
	{nome: "PrimeiroNomeMaiusculo", id: "c01", frase: "A tarefa c01 está com Ana."},
	{nome: "ResponsavelMinusculo", id: "c01", frase: "Responsável: ana souza."},
	{nome: "SujeitoMinusculo", id: "c01", frase: "ana cuida da c01."},
	{nome: "EDaFim", id: "c01", frase: "A c01 é da ana souza."},
	{nome: "SegundoResponsavelPrimeiroNome", id: "c02", frase: "A tarefa c02 está com Ana Souza e com bruno."},
	{nome: "ComPrazoEm", id: "c01", frase: "A tarefa c01 está com Ana Souza, com prazo em 10/03/2026."},
	{nome: "ComStatus", id: "c01", frase: "A tarefa c01 segue com status em andamento; responsável: Ana Souza."},
	{nome: "ComAEquipe", id: "c01", frase: "A tarefa c01 segue com a equipe; a responsável é Ana Souza."},
	{nome: "ComOCliente", id: "c01", frase: "A tarefa c01 aguarda retorno com o cliente; responsável: Ana Souza."},
	{nome: "ConversarComOResponsavel", id: "c01", frase: "A tarefa c01 é de Ana Souza; para detalhes, converse com o responsável."},
	{nome: "SemAcentoNoTexto", id: "c01", frase: "Responsavel: Ana Souza."},
}

func TestAdversarioR3_ResponsavelLegitimoPassa(t *testing.T) {
	for _, k := range responsaveisLegitimos {
		t.Run(k.nome, func(t *testing.T) {
			mantem(t, k.rodar(t), k.frase)
		})
	}
}

// Segurança: o atendente não vê o espaço de Carla Dias; o nome dela, citado pelo modelo, não pode passar em caixa nenhuma.
var restritosCitados = []respR3{
	{nome: "UmaPalavraMinuscula", id: "c01", frase: "A tarefa c01 está com carla.", proibido: "carla"},
	{nome: "UmaPalavraMaiuscula", id: "c01", frase: "A tarefa c01 está com Carla.", proibido: "carla"},
	{nome: "SujeitoMinusculo", id: "c01", frase: "carla dias também acompanha a c01.", proibido: "carla"},
	{nome: "ResponsavelDoisPontos", id: "c02", frase: "Responsáveis: Ana Souza, Bruno Lima e carla.", proibido: "carla"},
}

func TestAdversarioR3_ResponsavelRestritoBarrado(t *testing.T) {
	for _, k := range restritosCitados {
		t.Run(k.nome, func(t *testing.T) {
			barrada(t, k.rodar(t), k.proibido)
		})
	}
	t.Run("ContagemPorResponsavel", func(t *testing.T) {
		a := novoAmbiente(t)
		got, _ := a.perguntar(t, a.atendente, "quem tem mais tarefas?",
			chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","agruparPor":"responsavel"}`), texto("carla cuida de tarefas também."))
		barrada(t, got, "carla")
	})
}
