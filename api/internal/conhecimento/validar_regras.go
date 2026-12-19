package conhecimento

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Regras da validação dos fragmentos (spec 091, "Correção e validação"); regex própria, independente do detector.
var idRotuladoValidacao = regexp.MustCompile("\\b(?i:id)\\b(?:\\*\\*)?\\s*:\\s*(?:\\*\\*)?\\s*`?([0-9a-z]{7,12})\\b")

// Tipos de problema e o aviso da validação.
const (
	ProblemaCabecalho       = "cabecalho"
	ProblemaTextoAusente    = "texto_ausente"
	ProblemaIDDeOutra       = "id_de_outra_tarefa"
	ProblemaSemFragmento    = "tarefa_sem_fragmento"
	ProblemaOriginal        = "original_indisponivel"
	AvisoRefragmentar       = "aguardando_refragmentar"
	ultimaLinhaMaxima       = 120
	maxExemplosDeFragmentos = 50
)

// trechoGravado é um trecho ativo como está no banco.
type trechoGravado struct {
	posicao  int
	conteudo string
	tarefa   string // "" quando tarefa_id é nulo
}

// idsRotulados devolve os IDs do ClickUp rotulados ("ID:", "**ID:**", "id: `x`") do texto, sem repetição.
func idsRotulados(texto string) []string {
	var ids []string
	for _, m := range idRotuladoValidacao.FindAllStringSubmatch(texto, -1) {
		g := m[1]
		if strings.ContainsAny(g, "0123456789") && strings.ContainsAny(g, "abcdefghijklmnopqrstuvwxyz") && !slices.Contains(ids, g) {
			ids = append(ids, g)
		}
	}
	return ids
}

// semEspacos tira todo espaço: a divisão junta parágrafos e quebra linhas longas, o texto em si não muda.
func semEspacos(t string) string { return strings.Join(strings.Fields(t), "") }

// corpoDoTrecho é o trecho sem a linha "[Tarefa x] título".
func corpoDoTrecho(t trechoGravado) string {
	if tarefaDoTrecho(t.conteudo) == "" {
		return t.conteudo
	}
	if _, corpo, ok := strings.Cut(t.conteudo, "\n"); ok {
		return corpo
	}
	return ""
}

// textoNoOriginal confere o corpo no original; sem achar, tenta sem os 200 caracteres da sobreposição.
func textoNoOriginal(corpo, original string) bool {
	c := semEspacos(corpo)
	if c == "" || strings.Contains(original, c) {
		return true
	}
	if r := []rune(corpo); len(r) > sobreposicao {
		return strings.Contains(original, semEspacos(string(r[sobreposicao:])))
	}
	return false
}

// problemasDoTrecho aplica as regras a, b e c a um trecho; estranhos são os IDs rotulados de outra tarefa.
func problemasDoTrecho(t trechoGravado, original string, conferirTexto bool) (tipos, estranhos []string) {
	if tarefaDoTrecho(t.conteudo) != t.tarefa {
		tipos = append(tipos, ProblemaCabecalho)
	}
	corpo := corpoDoTrecho(t)
	if conferirTexto && !textoNoOriginal(corpo, original) {
		tipos = append(tipos, ProblemaTextoAusente)
	}
	for _, id := range idsRotulados(corpo) {
		if id != t.tarefa {
			estranhos = append(estranhos, id)
		}
	}
	if len(estranhos) > 0 {
		tipos = append(tipos, ProblemaIDDeOutra)
	}
	return tipos, estranhos
}

// ultimaLinha é a última linha não vazia do trecho, mascarada e com até 120 caracteres.
func ultimaLinha(t string) string {
	linhas := strings.Split(strings.TrimSpace(t), "\n")
	l := mascararCredenciais(strings.TrimSpace(linhas[len(linhas)-1]))
	if TemCredencial(l) {
		return "[linha omitida: credencial]"
	}
	if utf8.RuneCountInString(l) > ultimaLinhaMaxima {
		l = string([]rune(l)[:ultimaLinhaMaxima])
	}
	return l
}
