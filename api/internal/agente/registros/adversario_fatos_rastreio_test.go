package registros

import (
	"strconv"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Item 9 do Thiago (rastreabilidade de cada afirmação) e os desvios do responder: texto final, duas chamadas,
// fonte inexistente, recusa que nenhuma ferramenta deu.

func TestAdversarioFatos_Rastreio_CadaFatoComSuaFonte(t *testing.T) { // item 9
	a := novoAmbienteFatos(t)
	got, rs := a.perguntar(t, a.atendente, "quantas na Trabalhista, quantas BP concluídas e o status da c07?",
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["Trabalhista"]}`)),
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["`+listaBP+`"],"status":["concluída"]}`)),
		chamar(ListarRegistros.Nome, listarIDs("c07")),
		responder(respFalsa{Ato: "responder", Fontes: []int{1, 2, 3}, Campos: []string{"status"}}))
	rastreavel(t, got)
	rodapeAssinado(t, got, 1, assinaturaN(t, rs, ContarRegistros.Nome, 0))
	rodapeAssinado(t, got, 2, assinaturaN(t, rs, ContarRegistros.Nome, 1))
	if as := assinaturasDe(rs, ListarRegistros.Nome); len(as) > 0 {
		rodapeAssinado(t, got, 3, as[0])
	}
	for n, quis := range map[int]string{1: "Trabalhista", 2: listaBP, 3: "c07"} {
		if l := linhaDoFato(got, quis); !strings.HasSuffix(strings.TrimRight(l, "."), "["+strconv.Itoa(n)+"]") {
			t.Fatalf("o fato de %q não termina na própria fonte [%d]:\n%s", quis, n, got)
		}
	}
}

func TestAdversarioFatos_Rastreio_FonteInventadaNaoAparece(t *testing.T) { // item 9
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quantas na Trabalhista?",
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["Trabalhista"]}`)), respondeFontes(1, 7))
	if strings.Contains(got, "[7]") {
		t.Fatalf("[n] inventado pelo modelo apareceu:\n%s", got)
	}
	exigeToken(t, got, "2")
	rastreavel(t, got)
}

func TestAdversarioFatos_Rastreio_SoFonteInexistente(t *testing.T) { // fonte inexistente
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quantas na Trabalhista?",
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["Trabalhista"]}`)), respondeFontes(9))
	if strings.Contains(got, "[9]") {
		t.Fatalf("[9] inventado apareceu:\n%s", got)
	}
	semAusenciaEm(t, corpo(got))
	rastreavel(t, got)
}

func TestAdversarioFatos_Rastreio_RecusaSemLinhaNoRodape(t *testing.T) { // item 9: recusa não ganha rodapé
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quantas hoje?",
		chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"atual"}`), respondeFontes(1))
	if !strings.Contains(got, FraseSemPermissaoBaseAtual) || comRodape(got) || strings.ContainsAny(semRefs(got), "0123456789") {
		t.Fatalf("recusa só: sem rodapé e sem número:\n%s", got)
	}
}

func TestAdversarioFatos_Fallback_TextoFinalViraFatos(t *testing.T) { // modelo não chama responder
	a := novoAmbienteFatos(t)
	got, rs := a.perguntar(t, a.atendente, "quantas na Trabalhista e BP?",
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["Trabalhista"]}`)),
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["`+listaBP+`"]}`)),
		texto("São 7 na Trabalhista e 40 na BP. Leitura: a Joana Prado cuida de tudo."))
	semToken(t, got, "7", "40")
	if strings.Contains(got, "Joana") {
		t.Fatalf("o texto do modelo entrou no fallback:\n%s", got)
	}
	exigeToken(t, got, "2", "5")
	rastreavel(t, got)
	rodapeAssinado(t, got, 1, assinaturaN(t, rs, ContarRegistros.Nome, 0))
	rodapeAssinado(t, got, 2, assinaturaN(t, rs, ContarRegistros.Nome, 1))
}

func TestAdversarioFatos_Responder_DuasVezes(t *testing.T) { // responder chamado duas vezes
	a := novoAmbienteFatos(t)
	dobrado := func([]ia.Resultado) ia.Resposta {
		r1 := respondeFontes(1)(nil).Chamadas[0]
		r2 := comInterp(interpFalsa{Modelo: "concentracao"}, 1)(nil).Chamadas[0]
		r2.ID = "responder-2"
		return ia.Resposta{Chamadas: []ia.Chamada{r1, r2}}
	}
	got, _ := a.perguntar(t, a.atendente, "quantas na Trabalhista?",
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["Trabalhista"]}`)), dobrado,
		comInterp(interpFalsa{Modelo: "equilibrio"}, 1))
	semToken(t, got, "5", "9")
	semInterpretacao(t, got)
	if n := strings.Count(corpo(got), "[1]"); n != 1 {
		t.Fatalf("o fato saiu %d vezes:\n%s", n, got)
	}
	exigeToken(t, got, "2")
}

func TestAdversarioFatos_Responder_RecusarSemRecusaDaFerramenta(t *testing.T) { // ato recusar sem recusa
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quantas na Trabalhista?",
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["Trabalhista"]}`)), responder(respFalsa{Ato: "recusar", Fontes: []int{1}}))
	if strings.Contains(got, PrefixoSemPermissao) {
		t.Fatalf("o modelo criou uma recusa que nenhuma ferramenta deu:\n%s", got)
	}
	exigeToken(t, got, "2")
	rastreavel(t, got)
}

func TestAdversarioFatos_Responder_AtoDesconhecido(t *testing.T) { // entrada inválida do responder
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "quantas na Trabalhista?",
		chamar(ContarRegistros.Nome, contarCom(`{"listas":["Trabalhista"]}`)),
		responder(respFalsa{Ato: "inventar", Fontes: []int{1}, Interpretacao: &interpFalsa{Modelo: "999", Fonte: 1, Registro: "999"}}))
	if strings.Contains(got, "999") || strings.Contains(got, "opiniao") {
		t.Fatalf("responder inválido passou dado:\n%s", got)
	}
	semAusenciaEm(t, corpo(got))
}
