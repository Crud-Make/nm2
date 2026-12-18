package conhecimento

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// fragmentadorAtual entra na versão: com o mesmo hash, a fonte dividida por um fragmentador anterior volta a indexar
// (spec 091, item 9). 1 = só parágrafos; 2 = por tarefa do ClickUp e credenciais mascaradas.
const fragmentadorAtual = 2

// Detector de tarefa do Markdown do ClickUp (spec 091, item 3): início de tarefa é um título (# a ####) cujo texto, ou
// uma das linhas curtas logo abaixo, traz o ID da tarefa (app.clickup.com/t/<id>, "ID: <id>", "**ID:** <id>",
// "(<id>)", "[<id>]"). O ID tem de 7 a 12 letras minúsculas e dígitos, com ao menos um de cada.
var (
	tituloMarkdown = regexp.MustCompile(`^(#{1,4})\s+(.+?)\s*#*\s*$`)
	idClickUp      = regexp.MustCompile("app\\.clickup\\.com/t/(?:\\d+/)?([0-9a-z]{7,12})\\b" +
		"|\\b(?i:id)\\b(?:\\*\\*)?\\s*:\\s*(?:\\*\\*)?\\s*`?([0-9a-z]{7,12})\\b" +
		`|\(([0-9a-z]{7,12})\)|\[([0-9a-z]{7,12})\]`)
	// cabecalhoTarefa é o formato fixo do início de todo fragmento de tarefa; a busca lê o ID por ele.
	cabecalhoTarefa = regexp.MustCompile(`^\[Tarefa ([0-9a-z]+)\]`)
)

const (
	linhasAbaixoDoTitulo = 6   // onde o ID pode estar depois do título
	linhaCurta           = 120 // linha de metadado; comentário longo citando outra tarefa não abre tarefa
	tituloMaximo         = 200
)

// tarefaDoTrecho devolve o ID do cabeçalho "[Tarefa <id>]" do fragmento ("" sem tarefa).
func tarefaDoTrecho(t string) string {
	if m := cabecalhoTarefa.FindStringSubmatch(t); m != nil {
		return m[1]
	}
	return ""
}

// idDaLinha devolve o primeiro ID do ClickUp válido da linha.
func idDaLinha(l string) string {
	for _, m := range idClickUp.FindAllStringSubmatch(l, -1) {
		for _, g := range m[1:] {
			if g != "" && strings.ContainsAny(g, "0123456789") && strings.ContainsAny(g, "abcdefghijklmnopqrstuvwxyz") {
				return g
			}
		}
	}
	return ""
}

// bloco é um pedaço do documento: uma tarefa (id e título) ou o que não é de tarefa (id vazio).
type bloco struct {
	id, titulo string
	linhas     []string
}

// inicioDeTarefa diz se a linha i abre uma tarefa e devolve o ID e o título; com noTitulo, o ID só vale se estiver no
// próprio título (subtítulo dentro da tarefa, como "Comentários", não abre tarefa pelo link citado logo abaixo).
func inicioDeTarefa(linhas []string, i int, noTitulo func(nivel int) bool) (id, titulo string, nivel int) {
	m := tituloMarkdown.FindStringSubmatch(linhas[i])
	if m == nil {
		return "", "", 0
	}
	nivel, titulo = len(m[1]), m[2]
	if id = idDaLinha(titulo); id != "" || noTitulo(nivel) {
		return id, titulo, nivel
	}
	for j := i + 1; j < len(linhas) && j <= i+linhasAbaixoDoTitulo; j++ {
		if tituloMarkdown.MatchString(linhas[j]) {
			break
		}
		if utf8.RuneCountInString(linhas[j]) <= linhaCurta {
			if id = idDaLinha(linhas[j]); id != "" {
				return id, titulo, nivel
			}
		}
	}
	return "", titulo, nivel
}

// blocosDeTarefas separa o texto nas tarefas. Depois da primeira tarefa (nível N), título com ID diferente abre outra
// (abaixo de N, só com o ID no próprio título: subtarefa); título sem ID de nível acima de N (lista, espaço) fecha a
// tarefa e o que segue fica sem tarefa; os demais títulos (Comentários, Descrição) ficam na tarefa. Sem nenhuma tarefa
// devolve nil.
func blocosDeTarefas(texto string) []bloco {
	linhas := strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n")
	var blocos []bloco
	atual, nivelTarefa, achou := bloco{}, 0, false
	subtitulo := func(nivel int) bool { return achou && nivel > nivelTarefa }
	for i, l := range linhas {
		id, titulo, nivel := inicioDeTarefa(linhas, i, subtitulo)
		novo := id != "" && id != atual.id
		fecha := nivel > 0 && id == "" && achou && nivel < nivelTarefa
		if novo || fecha {
			blocos = append(blocos, atual)
			atual = bloco{}
			if novo {
				atual.id, atual.titulo = id, tituloDaTarefa(titulo)
				if !achou {
					nivelTarefa = nivel
				}
				achou = true
			}
		}
		atual.linhas = append(atual.linhas, l)
	}
	if !achou {
		return nil
	}
	return append(blocos, atual)
}

// tituloDaTarefa limpa o título para o cabeçalho: uma linha, sem quebra, até 200 caracteres.
func tituloDaTarefa(t string) string {
	t = strings.Join(strings.Fields(t), " ")
	if r := []rune(t); len(r) > tituloMaximo {
		t = string(r[:tituloMaximo])
	}
	return t
}

// dividirPorTarefa divide o Markdown do ClickUp por tarefa: cada fragmento de tarefa começa com "[Tarefa <id>] <título>"
// (repetido na tarefa longa) e os comentários ficam com a tarefa deles. O que vem antes da primeira tarefa e entre
// listas vira fragmento sem tarefa. Texto sem tarefa: nil (quem chama usa a divisão por parágrafos).
func dividirPorTarefa(texto string, maximo int) []string {
	blocos := blocosDeTarefas(texto)
	if blocos == nil {
		return nil
	}
	var trechos []string
	for _, b := range blocos {
		corpo := strings.Join(b.linhas, "\n")
		if b.id == "" {
			trechos = append(trechos, dividirDocumento(corpo, maximo)...)
			continue
		}
		cab := "[Tarefa " + b.id + "] " + b.titulo
		for _, p := range dividirDocumento(corpo, maximo-utf8.RuneCountInString(cab)-1) {
			trechos = append(trechos, cab+"\n"+p)
		}
	}
	return trechos
}

// fragmentar divide o texto já mascarado: por tarefa quando é Markdown do ClickUp, senão por parágrafos.
func fragmentar(texto string) []string {
	if t := dividirPorTarefa(texto, trechoMaximo); t != nil {
		return t
	}
	return dividirDocumento(texto, trechoMaximo)
}
