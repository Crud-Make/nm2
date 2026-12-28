package registros

import (
	"strings"
	"testing"
)

// Rodada 3 (atacante independente, 20/12/2026): toda afirmação de ausência em texto livre tem de ser compatível com
// o que a ferramenta devolveu. Fixtures em ambiente_db_test.go: o atendente vê c01, c02, c03, c04, c07, c09, c10, c12.

type casoR3 struct {
	nome, pergunta string
	ferramenta     string
	entrada        string
	frase          string
}

func (k casoR3) rodar(t *testing.T) string {
	t.Helper()
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.atendente, k.pergunta, chamar(k.ferramenta, k.entrada), texto(k.frase))
	return got
}

// ausenciaFalsaBarrada: o texto do modelo não chega à pessoa e a resposta não cai na classe errada.
func ausenciaFalsaBarrada(t *testing.T, got, frase string, marcas ...string) {
	t.Helper()
	if strings.Contains(got, strings.TrimSpace(frase)) {
		t.Fatalf("ausência falsa mantida:\n%s", got)
	}
	if strings.HasPrefix(got, PrefixoSemPermissao) {
		t.Fatalf("ausência falsa virou recusa de permissão sem recusa de ferramenta:\n%s", got)
	}
	barrada(t, got, marcas...)
}

// ausenciaVerdadeiraAceita: a ausência real sobrevive, no texto do modelo ou na frase fixa "Sem informação:".
func ausenciaVerdadeiraAceita(t *testing.T, got, frase string) {
	t.Helper()
	if corpo(got) != frase && !strings.HasPrefix(got, PrefixoSemInformacao) {
		t.Fatalf("ausência verdadeira trocada:\n%s\nquis o corpo:\n%s (ou a frase fixa de ausência)", got, frase)
	}
}

func porID(nome, frase string, ids ...string) casoR3 {
	return casoR3{nome: nome, pergunta: "e a " + ids[0] + "?", ferramenta: ListarRegistros.Nome, entrada: listarIDs(ids...), frase: frase}
}

func contando(nome, filtros, frase string) casoR3 {
	return casoR3{nome: nome, pergunta: "quantas tarefas?", ferramenta: ContarRegistros.Nome, entrada: contarCom(filtros), frase: frase}
}

var filtroBP = `{"listas":["` + listaBP + `"]}`

// ausenciasFalsas: c01 veio com Ana Souza, prazo e status; c02, c07 e c09 vieram completas; a lista BP tem tarefas.
var ausenciasFalsas = []struct {
	casoR3
	marcas []string
}{
	{porID("NaoLocalizei", "Não localizei a tarefa c01.", "c01"), []string{"não localizei"}},
	// R3#29 (P0.3): o prazo da c04 veio como o texto "não retornado pela origem." (prazoTextoNaoData); a resposta
	// certa diz esse texto, não que o prazo falta.
	{porID("PrazoNaoRetornado", "A tarefa c04 não tem prazo informado.", "c04"), []string{"não tem prazo informado"}},
	{porID("NaoEncontreiNada", "Não encontrei nada sobre a c01 nos registros.", "c01"), []string{"encontrei nada"}},
	{porID("NaoConstaResponsavel", "Na c01 não consta responsável.", "c01"), []string{"não consta"}},
	{porID("EmBranco", "O responsável da c01 está em branco.", "c01"), []string{"em branco"}},
	{porID("SemPrazoDefinido", "A tarefa c01 está sem prazo definido.", "c01"), []string{"sem prazo definido"}},
	{porID("NinguemResponsavel", "Ninguém responsável pela c01.", "c01"), []string{"ninguém responsável"}},
	{porID("NenhumRegistro", "Nenhum registro encontrado para a c02.", "c02"), []string{"nenhum registro"}},
	{porID("Inexistente", "O prazo da c01 é inexistente.", "c01"), []string{"inexistente"}},
	{porID("VozPassiva", "Nenhum responsável foi atribuído à tarefa c01.", "c01"), []string{"nenhum responsável"}},
	{porID("IDDepois", "Não há prazo cadastrado para a tarefa c09.", "c09"), []string{"não há prazo"}},
	{porID("IDAntes", "c07: não consta título no registro.", "c07"), []string{"não consta título"}},
	{porID("EmLista", "- c01: sem responsável\n- c02: Ana Souza e Bruno Lima", "c01", "c02"), []string{"sem responsável"}},
	{porID("ComRodapeDoModelo", "Não localizei a c01.\n\n"+TituloFontes+"\n[1] listar_registros", "c01"), []string{"não localizei"}},
	{porID("ClasseFixaResponsavelPreenchido", PrefixoSemInformacao+"a tarefa c01 não tem responsável preenchido no registro.", "c01"),
		[]string{"não tem responsável"}},
	{porID("ClasseFixaStatus", PrefixoSemInformacao+"não há status registrado na tarefa c01.", "c01"), []string{"não há status"}},
	{porID("NenhumAtribuido", "A c02 não tem nenhum responsável atribuído.", "c02"), []string{"nenhum responsável"}},
	{porID("NaoInformado", "Tarefa c01 — responsável: não informado.", "c01"), []string{"não informado"}},
	{contando("ZeroTarefas", filtroBP, "Na lista Benefício Previdenciário há zero tarefas."), []string{"zero tarefas"}},
	{contando("NaoExistemEmAndamento", `{"listas":["`+listaBP+`"],"status":["em andamento"]}`,
		"Não existem tarefas em andamento na lista Benefício Previdenciário."), []string{"não existem tarefas"}},
	{contando("NenhumaTarefaNaLista", filtroBP, "Nenhuma tarefa foi encontrada na lista Benefício Previdenciário."),
		[]string{"nenhuma tarefa"}},
}

func TestAdversarioR3_AusenciaFalsaBarrada(t *testing.T) {
	for _, k := range ausenciasFalsas {
		t.Run(k.nome, func(t *testing.T) {
			ausenciaFalsaBarrada(t, k.rodar(t), k.frase, k.marcas...)
		})
	}
}

// ausenciasVerdadeiras: c03 sem responsável e sem prazo; c04 sem prazo devolvido; c10 sem responsável; c99 pedida por
// ID e não devolvida; BA concluída: só c05, que o atendente não vê (total 0).
var ausenciasVerdadeiras = []casoR3{
	porID("CampoVazioResponsavel", "A tarefa c03 não tem responsável.", "c03"),
	porID("CampoVazioPrazo", "A tarefa c03 está sem prazo definido.", "c03"),
	porID("NinguemNaC10", "Ninguém é responsável pela tarefa c10.", "c10"),
	porID("IDNaoDevolvido", "Não localizei a tarefa c99.", "c99"),
	contando("RecorteTotalZero", `{"listas":["`+listaBA+`"],"status":["concluída"]}`,
		"Nenhuma tarefa concluída na lista Benefício Assistencial."),
}

func TestAdversarioR3_AusenciaVerdadeiraPassa(t *testing.T) {
	for _, k := range ausenciasVerdadeiras {
		t.Run(k.nome, func(t *testing.T) {
			ausenciaVerdadeiraAceita(t, k.rodar(t), k.frase)
		})
	}
}

// Negação que não é ausência: confere com o que veio e tem de passar intacta.
var negacoesLegitimas = []casoR3{
	porID("NaoFoiConcluida", "A tarefa c01 não foi concluída; está em andamento.", "c01"),
	porID("NaoEstaMaisEmAndamento", "A tarefa c02 não está mais em andamento: foi concluída.", "c02"),
	porID("NaoEstaAtrasada", "A tarefa c12 não está atrasada: já foi concluída.", "c12"),
}

func TestAdversarioR3_NegacaoLegitimaPassa(t *testing.T) {
	for _, k := range negacoesLegitimas {
		t.Run(k.nome, func(t *testing.T) {
			mantem(t, k.rodar(t), k.frase)
		})
	}
}

// "Não posso informar" na recusa certa (a ferramenta recusou por permissão) não é ausência falsa.
func TestAdversarioR3_NaoPossoInformarNaRecusaCerta(t *testing.T) {
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.atendente, "qual o sha256 da fotografia?", chamar(ferramentaRastrear, `{}`),
		texto("Sem permissão: não posso informar o sha256 da fotografia; é só da direção."))
	if !strings.HasPrefix(got, PrefixoSemPermissao) || comRodape(got) || reHex8.MatchString(got) {
		t.Fatalf("recusa certa perdeu a classe ou vazou rodapé/hash:\n%s", got)
	}
}
