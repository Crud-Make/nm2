package acervo

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
)

// maxFontes é quantas fontes distintas o rodapé mostra (spec 089, item 3).
const maxFontes = 5

// comFontes acrescenta ao texto as fontes dos trechos que voltaram nesta resposta, por nota decrescente: o código cita,
// não o modelo, então o Caco não tem como citar o que não consultou. Sem trecho, o texto fica como veio.
func comFontes(texto string, trechos []Trecho) string {
	if len(trechos) == 0 {
		return texto
	}
	ordem := slices.Clone(trechos)
	slices.SortStableFunc(ordem, func(a, b Trecho) int {
		switch {
		case a.Nota > b.Nota:
			return -1
		case a.Nota < b.Nota:
			return 1
		}
		return 0
	})
	var b strings.Builder
	vistas := map[string]bool{}
	for _, t := range ordem {
		chave := t.Fonte + "\x00" + t.Tarefa // o mesmo arquivo do ClickUp aparece uma vez por tarefa
		if len(vistas) == maxFontes || t.Fonte == "" || vistas[chave] {
			continue
		}
		vistas[chave] = true
		b.WriteString("\n- " + rotulo(t))
		if t.Tarefa != "" {
			b.WriteString(" · tarefa " + t.Tarefa)
		}
		if t.LinkTarefa != "" {
			b.WriteString(" ([abrir no NM](" + t.LinkTarefa + "))")
		}
		if t.LinkClickUp != "" {
			b.WriteString(" ([abrir no ClickUp](" + t.LinkClickUp + "))")
		}
		if t.Link != "" {
			b.WriteString(" — " + t.Link)
		}
	}
	if b.Len() == 0 {
		return texto
	}
	return semBlocoDeFontes(texto) + "\n\n" + equipe.RodapeFontes + b.String()
}

// cabecalhoTarefa é a primeira linha do fragmento do Markdown do ClickUp: "[Tarefa <id>] <título>" (spec 091, item 3).
var cabecalhoTarefa = regexp.MustCompile(`^\[Tarefa ([A-Za-z0-9_-]+)\]`)

// tarefaDe devolve o ID da tarefa quando o trecho começa pelo cabeçalho; senão, vazio.
func tarefaDe(conteudo string) string {
	if m := cabecalhoTarefa.FindStringSubmatch(conteudo); m != nil {
		return m[1]
	}
	return ""
}

// idNativo é o ID que o ClickUp gera (letras minúsculas e dígitos), o único que abre por app.clickup.com/t/<id>.
var idNativo = regexp.MustCompile(`^[0-9a-z]{7,12}$`)

// linkClickUp devolve o link da tarefa no ClickUp ("" sem tarefa ou com ID customizado).
func linkClickUp(id string) string {
	if !idNativo.MatchString(id) {
		return ""
	}
	return "https://app.clickup.com/t/" + id
}

func rotulo(t Trecho) string {
	if t.Caminho != "" {
		return t.Caminho
	}
	return t.Fonte
}

// semBlocoDeFontes tira um bloco final de fontes que o próprio modelo escreveu: só quando, do fim para cima, há apenas
// itens de lista e linhas vazias até um título que começa por "Fonte".
func semBlocoDeFontes(texto string) string {
	linhas := strings.Split(texto, "\n")
	for i := len(linhas) - 1; i >= 0; i-- {
		l := strings.TrimSpace(linhas[i])
		switch {
		case l == "" || ehItem(l):
			continue
		case strings.HasPrefix(strings.ToLower(strings.TrimLeft(l, "#*_ ")), "fonte"):
			return strings.TrimRight(strings.Join(linhas[:i], "\n"), " \n")
		}
		return texto
	}
	return texto
}

func ehItem(l string) bool {
	if strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* ") || strings.HasPrefix(l, "• ") {
		return true
	}
	n := strings.IndexFunc(l, func(r rune) bool { return !unicode.IsDigit(r) })
	return n > 0 && (l[n] == '.' || l[n] == ')')
}
