package conhecimento

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// fragmentadorAtual entra na versão: com o mesmo hash, a fonte dividida por um fragmentador anterior volta a indexar
// (spec 091, item 9). 1 = só parágrafos; 2 = por tarefa do ClickUp e credenciais mascaradas; 3 = limites de subtarefa
// corrigidos (subtarefa com o ID rotulado abaixo do título não fica mais dentro da tarefa anterior); 4 = arquivo com o
// marcador registro-clickup cortado pelo marcador (spec 091, 3ª rodada); 5 = tabela com nome, valor, título e cabeçalho
// juntos (spec 105); 6 = máscara de senha que não apaga palavra comum; 7 = máscara que acha a senha sem "senha:" e a
// chave de serviço (spec 115, item 18). A versão lida em parte grava o número negativo: a refeita automática não insiste
// nela, mas o Reindexar (rota reindexar) lê de novo.
const fragmentadorAtual = 7

// Detector de tarefa do Markdown do ClickUp (spec 091, item 3): início de tarefa é um título (# a ####) cujo texto, ou
// uma das linhas curtas logo abaixo, traz o ID da tarefa. O ID tem de 7 a 12 letras minúsculas e dígitos, com ao menos
// um de cada. ID rotulado ("ID: <id>", "**ID:** <id>", "id: `<id>`") é o metadado da própria tarefa; ID citado
// (app.clickup.com/t/<id>, "(<id>)", "[<id>]") pode ser só a menção a outra tarefa num comentário.
var (
	tituloMarkdown = regexp.MustCompile(`^(#{1,4})\s+(.+?)\s*#*\s*$`)
	idRotulado     = regexp.MustCompile("\\b(?i:id)\\b(?:\\*\\*)?\\s*:\\s*(?:\\*\\*)?\\s*`?([0-9a-z]{7,12})\\b")
	idCitado       = regexp.MustCompile("app\\.clickup\\.com/t/(?:\\d+/)?([0-9a-z]{7,12})\\b" +
		`|\(([0-9a-z]{7,12})\)|\[([0-9a-z]{7,12})\]`)
	idClickUp = regexp.MustCompile(idRotulado.String() + "|" + idCitado.String())
	// cabecalhoTarefa é o formato fixo do início de todo fragmento de tarefa; a busca lê o ID por ele. Aceita os
	// caracteres do ID do marcador (registroClickUp), como o ID customizado do ClickUp.
	cabecalhoTarefa = regexp.MustCompile(`^\[Tarefa ([A-Za-z0-9_-]+)\]`)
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

// idDaLinha devolve o primeiro ID do ClickUp válido da linha, rotulado ou citado.
func idDaLinha(l string) string { return primeiroID(idClickUp, l) }

// primeiroID devolve o primeiro ID válido (letra e dígito) que o padrão acha na linha.
func primeiroID(padrao *regexp.Regexp, l string) string {
	for _, m := range padrao.FindAllStringSubmatch(l, -1) {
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

// inicioDeTarefa diz se a linha i abre uma tarefa e devolve o ID e o título. Vale o ID do próprio título; senão o
// rotulado de uma das linhas curtas logo abaixo (antes do próximo título); o citado ali só quando aceitaCitado(nivel):
// subtítulo dentro da tarefa, como "Comentários", não abre tarefa pelo link de outra tarefa citado logo abaixo.
func inicioDeTarefa(linhas []string, i int, aceitaCitado func(nivel int) bool) (id, titulo string, nivel int) {
	m := tituloMarkdown.FindStringSubmatch(linhas[i])
	if m == nil {
		return "", "", 0
	}
	nivel, titulo = len(m[1]), m[2]
	if id = idDaLinha(titulo); id != "" {
		return id, titulo, nivel
	}
	citado := ""
	for j := i + 1; j < len(linhas) && j <= i+linhasAbaixoDoTitulo; j++ {
		if tituloMarkdown.MatchString(linhas[j]) {
			break
		}
		if utf8.RuneCountInString(linhas[j]) > linhaCurta {
			continue
		}
		if id = primeiroID(idRotulado, linhas[j]); id != "" {
			return id, titulo, nivel
		}
		if citado == "" {
			citado = primeiroID(idCitado, linhas[j])
		}
	}
	if aceitaCitado(nivel) {
		return citado, titulo, nivel
	}
	return "", titulo, nivel
}

// blocosDeTarefas separa o texto nas tarefas. Depois da primeira tarefa (nível N), título com ID diferente abre outra
// (abaixo de N, só com o ID no título ou rotulado logo abaixo: subtarefa); título sem ID de nível acima de N (lista,
// espaço) fecha a tarefa e o que segue fica sem tarefa; os demais títulos (Comentários, Descrição) ficam na tarefa.
// Garantia contra fragmento com o ID de outra tarefa: linha com ID rotulado diferente do bloco atual, sem título que a
// abra (formato inesperado), abre um bloco nessa linha, com o título da linha não vazia anterior se curta. Sem nenhuma
// tarefa devolve nil.
func blocosDeTarefas(texto string) []bloco {
	linhas := strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n")
	var blocos []bloco
	atual, nivelTarefa, achou := bloco{}, 0, false
	aceitaCitado := func(nivel int) bool { return !achou || nivel <= nivelTarefa }
	for i, l := range linhas {
		id, titulo, nivel := inicioDeTarefa(linhas, i, aceitaCitado)
		if nivel == 0 && achou {
			if id = primeiroID(idRotulado, l); id != "" {
				titulo = tituloAnterior(linhas[:i])
			}
		}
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

// tituloAnterior devolve a última linha não vazia (sem marcas de título ou lista) se for curta, senão "(sem título)".
func tituloAnterior(linhas []string) string {
	for k := len(linhas) - 1; k >= 0; k-- {
		if t := strings.TrimLeft(strings.TrimSpace(linhas[k]), "#-* "); t != "" {
			if utf8.RuneCountInString(t) <= linhaCurta {
				return t
			}
			break
		}
	}
	return "(sem título)"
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

// fragmentar divide o texto já mascarado: pelo marcador registro-clickup quando houver; senão por tarefa do Markdown
// do ClickUp (fragmentador 3); senão por parágrafos, com a tabela grande cortada entre linhas (fragmentador 5).
func fragmentar(texto string) []string {
	if t := dividirPorMarcador(texto, trechoMaximo); t != nil {
		return t
	}
	if t := dividirPorTarefa(texto, trechoMaximo); t != nil {
		return t
	}
	return dividirComTabelas(texto, trechoMaximo)
}
