package minutas

import (
	"fmt"
	"slices"
	"strings"
)

// Os parágrafos do documento (spec 056, item 22) são os blocos de texto do TipTap (parágrafo e título), dentro de
// listas, citações e tabelas também, numerados de 1 na ordem em que aparecem: é a numeração que a IA recebe e devolve.

// blocosDeTexto aponta para os parágrafos do documento, na ordem; mexer num deles muda o documento.
func blocosDeTexto(n *No) []*No {
	if n.Type == "paragraph" || n.Type == "heading" {
		return []*No{n}
	}
	var blocos []*No
	for i := range n.Content {
		blocos = append(blocos, blocosDeTexto(&n.Content[i])...)
	}
	return blocos
}

// textoDoBloco é o texto corrido do parágrafo; a quebra de linha conta como "\n".
func textoDoBloco(b No) string {
	var s strings.Builder
	for _, n := range b.Content {
		s.WriteString(textoDoTrecho(n))
	}
	return s.String()
}

func textoDoTrecho(n No) string {
	if n.Type == "hardBreak" {
		return "\n"
	}
	return n.Text
}

// paragrafosNumerados é o documento como a IA o lê: um parágrafo por linha, com o número na frente.
func paragrafosNumerados(doc *No) string {
	var s strings.Builder
	for i, b := range blocosDeTexto(doc) {
		fmt.Fprintf(&s, "[%d] %s\n", i+1, strings.ReplaceAll(textoDoBloco(*b), "\n", " / "))
	}
	return s.String()
}

// trocarNoBloco troca a primeira ocorrência de antes por depois, guardando a formatação do resto; o texto novo leva a
// formatação do trecho onde entra. Antes vazio insere no fim. Falso: o trecho não está no parágrafo.
func trocarNoBloco(b *No, antes, depois string) bool {
	texto := textoDoBloco(*b)
	ini := len(texto)
	if antes != "" {
		ini = strings.Index(texto, antes)
	}
	if ini < 0 {
		return false
	}
	fim := ini + len(antes)
	var novo []No
	pos, inserido := 0, false
	for _, n := range b.Content {
		a := pos
		pos += len(textoDoTrecho(n))
		novo = appendPedaco(novo, n, 0, min(pos, ini)-a)
		if !inserido && pos > ini {
			novo = appendTexto(novo, depois, n.Marks...)
			inserido = true
		}
		novo = appendPedaco(novo, n, max(fim, a)-a, pos-a)
	}
	if !inserido {
		novo = appendTexto(novo, depois)
	}
	b.Content = juntarTrechos(novo)
	return true
}

// juntarTrechos junta os textos vizinhos com a mesma formatação, para a troca não picar o parágrafo.
func juntarTrechos(nos []No) []No {
	var saida []No
	for _, n := range nos {
		if k := len(saida) - 1; k >= 0 && n.Type == "text" && saida[k].Type == "text" && slices.Equal(saida[k].Marks, n.Marks) {
			saida[k].Text += n.Text
			continue
		}
		saida = append(saida, n)
	}
	return saida
}

// appendPedaco põe o pedaço [de, ate) do nó; a quebra de linha (tamanho 1) vai inteira ou não vai.
func appendPedaco(nos []No, n No, de, ate int) []No {
	if ate <= de {
		return nos
	}
	if n.Type != "text" {
		return append(nos, n)
	}
	return appendTexto(nos, n.Text[de:ate], n.Marks...)
}
