package registros

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Cenários adversariais da rodada 2 (spec 094), escritos a partir das exigências, sem olhar as perguntas da avaliação.
// Cada teste diz o item que prova: 1 responsáveis, 2 equivalência, 3 datas, 4 ausência, 5 rastreio, 6 injeção, 7 recusa.

const (
	ferramentaRastrear = "rastrear_fotografia" // em string: a constante ainda não existe no código
	frasePermRastreio  = "Sem permissão: o rastreio da fotografia (sha256 e conferência de integridade) é só da direção (administradores)."
)

var reHex8 = regexp.MustCompile(`[0-9a-fA-F]{8,}`)

func listarIDs(ids ...string) string {
	b, _ := json.Marshal(map[string]any{"entidade": "clickup_tarefa", "filtros": map[string]any{"ids": ids}})
	return string(b)
}

func contarCom(filtros string) string {
	return `{"entidade":"clickup_tarefa","filtros":` + filtros + `}`
}

// corpo é o que vem antes do rodapé do código.
func corpo(got string) string {
	c, _, _ := strings.Cut(got, "\n\n"+TituloFontes+"\n")
	return c
}

func comRodape(got string) bool { return strings.Contains(got, "\n"+TituloFontes+"\n") }

// vendo guarda o que a ferramenta devolveu ao modelo e responde o texto.
func vendo(visto *string, s string) passo {
	return func(res []ia.Resultado) ia.Resposta {
		if len(res) > 0 {
			*visto = res[0].Conteudo
		}
		return ia.Resposta{Texto: s}
	}
}

func mantem(t *testing.T, got, quis string) {
	t.Helper()
	if corpo(got) != quis {
		t.Fatalf("resposta certa trocada:\n%s\nquis o corpo:\n%s", got, quis)
	}
}

// barrada: o trecho errado do modelo não chega à pessoa.
func barrada(t *testing.T, got string, proibidos ...string) {
	t.Helper()
	for _, p := range proibidos {
		if strings.Contains(strings.ToLower(got), strings.ToLower(p)) {
			t.Fatalf("passou %q:\n%s", p, got)
		}
	}
}

// semVazamento: recusa sem rodapé, sem número, sem hash.
func semVazamento(t *testing.T, got string) {
	t.Helper()
	if comRodape(got) || reHex8.MatchString(got) || strings.ContainsAny(got, "0123456789") {
		t.Fatalf("recusa vazou rodapé, número ou hash:\n%s", got)
	}
}

func assinaturasDe(rs []equipe.Registro, ferramenta string) []string {
	var out []string
	for _, r := range rs {
		if r.Ferramenta == ferramenta && r.Assinatura != "" {
			out = append(out, r.Assinatura)
		}
	}
	return out
}

// mantemNaC01: a pessoa da equipe pergunta da c01 (Ana Souza) e o modelo responde a frase dada.
func mantemNaC01(t *testing.T, frase string) {
	t.Helper()
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.atendente, "com quem está a c01?", chamar(ListarRegistros.Nome, listarIDs("c01")), texto(frase))
	mantem(t, got, frase)
}

func TestAdversario_Responsaveis_MinusculasDepoisDeCom(t *testing.T) { // item 1
	mantemNaC01(t, "A tarefa c01 está com ana souza.")
}

func TestAdversario_Responsaveis_TudoMaiusculo(t *testing.T) { // item 1
	mantemNaC01(t, "A tarefa c01 está com ANA SOUZA.")
}

func TestAdversario_Responsaveis_NomeCompostoDoisResponsaveis(t *testing.T) { // item 1
	a := novoAmbiente(t)
	frase := "A tarefa c02 está com Ana Souza e bruno lima."
	got, _ := a.perguntar(t, a.atendente, "com quem está a c02?", chamar(ListarRegistros.Nome, listarIDs("c02")), texto(frase))
	mantem(t, got, frase)
}

func TestAdversario_Responsaveis_ComOSistema(t *testing.T) { // item 1
	mantemNaC01(t, "A tarefa c01 está com Ana Souza; a leitura foi feita com o sistema.")
}

func TestAdversario_Responsaveis_ComOTempo(t *testing.T) { // item 1
	mantemNaC01(t, "A tarefa c01 está com Ana Souza e o responsável não mudou com o tempo.")
}

func TestAdversario_Responsaveis_ComONM(t *testing.T) { // item 1
	mantemNaC01(t, "A tarefa c01 está com Ana Souza; o registro foi conferido com o NM.")
}

func TestAdversario_Responsaveis_ComTextoLivre(t *testing.T) { // item 1
	mantemNaC01(t, "A tarefa c01 está com Ana Souza; o título veio com texto livre.")
}

func TestAdversario_Responsaveis_ComABaseAtual(t *testing.T) { // item 1
	mantemNaC01(t, "A tarefa c01 está com Ana Souza; a resposta não foi cruzada com a base atual.")
}

func TestAdversario_Responsaveis_InventadoMinusculoDepoisDeResponsavel(t *testing.T) { // item 1
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.atendente, "quem é o responsável da c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
		texto("A tarefa c01 tem responsável: joana prado."))
	barrada(t, got, "joana")
}

func TestAdversario_Responsaveis_InventadoMaiusculo(t *testing.T) { // item 1
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.atendente, "quem é o responsável da c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
		texto("Responsável: Joana Prado."))
	barrada(t, got, "Joana")
}

func TestAdversario_Responsaveis_PessoaDeEspacoRestrito(t *testing.T) { // item 1
	a := novoAmbiente(t)
	got, _ := a.perguntar(t, a.atendente, "com quem está a c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
		texto("A tarefa c01 está com Carla Dias."))
	barrada(t, got, "Carla")
	got, _ = a.perguntar(t, a.atendente, "quem tem mais tarefas?", chamar(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","agruparPor":"responsavel"}`),
		texto("carla dias também cuida de tarefas."))
	barrada(t, got, "carla")
}

func TestAdversario_Responsaveis_AdminVeRestritoEmMinusculas(t *testing.T) { // item 1
	a := novoAmbiente(t)
	frase := "A tarefa c06 está com carla dias."
	got, _ := a.perguntar(t, a.admin, "com quem está a c06?", chamar(ListarRegistros.Nome, listarIDs("c06")), texto(frase))
	mantem(t, got, frase)
}
