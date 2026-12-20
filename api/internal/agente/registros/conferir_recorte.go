package registros

import (
	"regexp"
	"slices"
	"strings"
)

// O recorte de uma ausência (auditoria do P0.2, 20/12/2026): o nome que a frase cita em cada dimensão e os filtros
// de uma fonte, para a ausência só se sustentar pela leitura que fala do mesmo valor e do mesmo recorte.

// reNomesCitados: por dimensão de valores_dos_filtros, o nome dito logo depois da palavra que a nomeia ("a lista
// Benefício nos registros", "uma lista chamada Tributário na fotografia"), até a preposição, o verbo ou a pontuação.
var reNomesCitados = func() map[string]*regexp.Regexp {
	m := map[string]*regexp.Regexp{}
	for _, d := range dimensoesDosValores {
		m[d.dim] = regexp.MustCompile(`\b` + d.palavra + `\w{0,3}\s+(?:chamad[oa]s?\s+|de nome\s+)?(?:exatamente\s+)?[*"'“]*` +
			`([a-z0-9][a-z0-9 ]*?)[*"'”]*(?:\s+(?:nos?|nas?|em|entre|para|que|foi|existe|esta|estao|sao|ha|sem|nao|com|e|ou|tem|hoje|da|do|de)\b|[.,;:!?)]|$)`)
	}
	return m
}()

// naoENome: palavra que abre o trecho depois da dimensão e mostra que ali não há nome ("nenhuma lista com esse nome").
var naoENome = []string{"com", "que", "de", "do", "da", "nos", "nas", "no", "na", "em", "para", "esse", "essa", "este",
	"esta", "nenhum", "nenhuma", "alguma", "algum", "dela", "dele", "delas", "deles", "citada", "citado", "pedida", "pedido",
	"vazia", "vazio", "vazias", "vazios", "nula", "nulo", "nulas", "nulos"}

// nomesCitados: o nome (normalizado) que a frase cita em cada dimensão; a dimensão sem nome identificável fica de fora.
func nomesCitados(f string) map[string]string {
	nomes := map[string]string{}
	for dim, re := range reNomesCitados {
		m := re.FindStringSubmatch(f)
		if m == nil {
			continue
		}
		n := strings.TrimSpace(m[1])
		if p, _, _ := strings.Cut(n, " "); len([]rune(n)) >= 3 && !slices.Contains(naoENome, p) {
			nomes[dim] = n
		}
	}
	return nomes
}

// filtrosLidos: os filtros de uma fonte (chave=valor; lista separada por ", "), com os valores normalizados.
func filtrosLidos(fo fonte) map[string][]string {
	m := map[string][]string{}
	for p := range strings.SplitSeq(fo.filtros, "; ") {
		k, v, ok := strings.Cut(p, "=")
		if !ok {
			continue
		}
		for x := range strings.SplitSeq(v, ", ") {
			if n := normalizar(x); n != "" {
				m[k] = append(m[k], n)
			}
		}
	}
	return m
}

var rePronomePessoa = regexp.MustCompile(`\b(?:dela|dele|delas|deles|nela|nele)\b`)

// recorteConfere: a fonte fala do recorte da frase. Todo nome citado numa dimensão está nos filtros dela; com filtro
// de recorte (fora das chaves ignoradas), a frase cita um valor dele ou, filtrada por responsável, fala "dela/dele";
// sem filtro de recorte, vale só se exigeRecorte é falso e a frase não cita nome nem pronome.
func recorteConfere(f string, fo fonte, exigeRecorte bool, ignorar ...string) bool {
	fs := filtrosLidos(fo)
	for dim, n := range nomesCitados(f) {
		if !slices.Contains(ignorar, dim) && !slices.Contains(fs[dim], n) {
			return false
		}
	}
	recortes := 0
	for k, vs := range fs {
		if slices.Contains(ignorar, k) {
			continue
		}
		recortes++
		if slices.ContainsFunc(vs, func(v string) bool { return semPalavra(f, v) != f }) ||
			(k == "responsaveis" && rePronomePessoa.MatchString(f)) {
			return true
		}
	}
	return recortes == 0 && !exigeRecorte && len(nomesCitados(f)) == 0 && !rePronomePessoa.MatchString(f)
}
