package conhecimento

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// registroClickUp abre cada tarefa do export do ClickUp (spec 091, 3ª rodada; fragmentador 4). Copiado de
// controladoria/clickup_ler.go:21 (reRegistro), não importado: o conhecimento não depende da controladoria.
var registroClickUp = regexp.MustCompile(`<!--\s*registro-clickup:([A-Za-z0-9_-]+)\s*-->`)

const (
	prefixoLista = "# Lista:"
	// corpoMinimo: o ID do marcador não tem tamanho máximo, e um cabeçalho enorme zeraria o limite do cortar.
	corpoMinimo = 2 * sobreposicao
)

// dividirPorMarcador corta o export do ClickUp pelo marcador, a regra do LerClickUp (spec 077): a tarefa vai do fim do
// seu marcador ao próximo marcador ou ao fim; o marcador sai do texto e o ID vai no cabeçalho. O texto antes do
// primeiro marcador vira fragmento sem tarefa, e a lista dele, a segunda linha do cabeçalho. Sem marcador: nil.
func dividirPorMarcador(texto string, maximo int) []string {
	locs := registroClickUp.FindAllStringSubmatchIndex(texto, -1)
	if len(locs) == 0 {
		return nil
	}
	preambulo := texto[:locs[0][0]]
	trechos := dividirDocumento(preambulo, maximo)
	lista := listaDoPreambulo(preambulo)
	for i, l := range locs {
		fim := len(texto)
		if i+1 < len(locs) {
			fim = locs[i+1][0]
		}
		id, corpo := texto[l[2]:l[3]], texto[l[1]:fim]
		cab := "[Tarefa " + id + "] " + tituloDoRegistro(id, corpo)
		if lista != "" {
			cab += "\nLista: " + lista
		}
		trechos = append(trechos, trechosDaTarefa(cab, corpo, maximo)...)
	}
	return trechos
}

// trechosDaTarefa repete o cabeçalho em cada parte do corpo; a sobreposição fica dentro da tarefa. Corpo vazio ainda dá
// um trecho, para toda tarefa marcada ter trecho.
func trechosDaTarefa(cab, corpo string, maximo int) []string {
	partes := dividirDocumento(corpo, max(maximo-utf8.RuneCountInString(cab)-1, corpoMinimo))
	if len(partes) == 0 {
		return []string{cab}
	}
	trechos := make([]string, len(partes))
	for i, p := range partes {
		trechos[i] = cab + "\n" + p
	}
	return trechos
}

// listaDoPreambulo devolve o nome da linha "# Lista:" do texto antes do primeiro marcador ("" sem lista); com mais de
// uma, vale a última, a que fica logo acima das tarefas.
func listaDoPreambulo(preambulo string) string {
	lista := ""
	for _, l := range strings.Split(preambulo, "\n") {
		nome, ok := strings.CutPrefix(strings.TrimSpace(l), prefixoLista)
		if nome = tituloDaTarefa(nome); ok && nome != "" {
			lista = nome
		}
	}
	return lista
}

// tituloDoRegistro é o primeiro título "#" do bloco fora de bloco ```, sem os "#", como o LerClickUp
// (controladoria/clickup_ler.go:47); sem título, "Tarefa do ClickUp <id>".
func tituloDoRegistro(id, bloco string) string {
	codigo := false
	for _, l := range strings.Split(bloco, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "```") {
			codigo = !codigo
			continue
		}
		if t := tituloDaTarefa(strings.TrimLeft(l, "#")); !codigo && strings.HasPrefix(l, "#") && t != "" {
			return t
		}
	}
	return "Tarefa do ClickUp " + id
}
