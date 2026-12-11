package minutas

import (
	"regexp"
	"strings"
)

// No é um nó do documento do TipTap (formato JSON do ProseMirror), como o editor do front grava.
type No struct {
	Type    string         `json:"type"`
	Attrs   map[string]any `json:"attrs,omitempty"`
	Content []No           `json:"content,omitempty"`
	Text    string         `json:"text,omitempty"`
	Marks   []Marca        `json:"marks,omitempty"`
}

// Marca é a formatação de um trecho de texto (bold, italic).
type Marca struct {
	Type string `json:"type"`
}

var (
	reTitulo   = regexp.MustCompile(`^(#{1,3})\s+(.*)$`)
	reItem     = regexp.MustCompile(`^[-*•]\s+(.*)$`)
	reNumerado = regexp.MustCompile(`^\d+[.)]\s+(.*)$`)
	reEnfase   = regexp.MustCompile(`\*\*(.+?)\*\*|\*(.+?)\*`)
)

// documento converte o texto do modelo (Markdown simples: títulos, listas, negrito e itálico) para o TipTap.
func documento(texto string) No {
	doc := No{Type: "doc"}
	var lista *No
	fecharLista := func() {
		if lista != nil {
			doc.Content = append(doc.Content, *lista)
			lista = nil
		}
	}
	for linha := range strings.SplitSeq(strings.ReplaceAll(texto, "\r\n", "\n"), "\n") {
		linha = strings.TrimSpace(linha)
		tipoLista, item := itemDeLista(linha)
		if tipoLista == "" || (lista != nil && lista.Type != tipoLista) {
			fecharLista()
		}
		switch {
		case tipoLista != "":
			if lista == nil {
				lista = &No{Type: tipoLista}
			}
			lista.Content = append(lista.Content, No{Type: "listItem", Content: []No{paragrafo(item)}})
		case linha == "":
		case reTitulo.MatchString(linha):
			m := reTitulo.FindStringSubmatch(linha)
			doc.Content = append(doc.Content, No{Type: "heading", Attrs: map[string]any{"level": len(m[1])}, Content: trechos(m[2])})
		default:
			doc.Content = append(doc.Content, paragrafo(linha))
		}
	}
	fecharLista()
	if len(doc.Content) == 0 {
		doc.Content = []No{{Type: "paragraph"}}
	}
	return doc
}

func itemDeLista(linha string) (string, string) {
	if m := reItem.FindStringSubmatch(linha); m != nil {
		return "bulletList", m[1]
	}
	if m := reNumerado.FindStringSubmatch(linha); m != nil {
		return "orderedList", m[1]
	}
	return "", ""
}

func paragrafo(s string) No {
	return No{Type: "paragraph", Content: trechos(s)}
}

// trechos separa o texto em pedaços com e sem ênfase; o TipTap não aceita nó de texto vazio.
func trechos(s string) []No {
	var nos []No
	ultimo := 0
	for _, g := range reEnfase.FindAllStringSubmatchIndex(s, -1) {
		nos = appendTexto(nos, s[ultimo:g[0]])
		switch {
		case g[2] >= 0:
			nos = appendTexto(nos, s[g[2]:g[3]], Marca{Type: "bold"})
		default:
			nos = appendTexto(nos, s[g[4]:g[5]], Marca{Type: "italic"})
		}
		ultimo = g[1]
	}
	return appendTexto(nos, s[ultimo:])
}

func appendTexto(nos []No, t string, marcas ...Marca) []No {
	if t == "" {
		return nos
	}
	return append(nos, No{Type: "text", Text: t, Marks: marcas})
}

// Nós e marcas que o editor grava e o .docx sabe montar; a marca comentario fica no editor e o .docx a ignora;
// quadroResumo e destaque são o Visual Law (spec 066-G).
var (
	nosAceitos = map[string]bool{
		"doc": true, "paragraph": true, "heading": true, "text": true, "hardBreak": true, "blockquote": true,
		"bulletList": true, "orderedList": true, "listItem": true,
		"table": true, "tableRow": true, "tableHeader": true, "tableCell": true,
		"quadroResumo": true,
	}
	marcasAceitas = map[string]bool{"bold": true, "italic": true, "comentario": true, "destaque": true}
)

// conhecido diz se o nó e tudo abaixo dele usam só nós e marcas aceitos.
func conhecido(n No) bool {
	if !nosAceitos[n.Type] {
		return false
	}
	for _, m := range n.Marks {
		if !marcasAceitas[m.Type] {
			return false
		}
	}
	for _, f := range n.Content {
		if !conhecido(f) {
			return false
		}
	}
	return true
}
