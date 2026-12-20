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

// recorteConfere: a fonte fala do recorte exato da frase (falha fechada, segunda auditoria do P0). Todo nome citado
// numa dimensão está nos filtros dela, e todo filtro (fora das chaves ignoradas: agrupamento e situação da lacuna) tem
// todos os seus valores ditos na frase; "dela/dele" só faz as vezes de um único responsável filtrado que a pergunta
// nomeia. Sem filtro, vale só se exigeRecorte é falso e a frase não cita nome nem pronome.
func recorteConfere(f, pergunta string, fo fonte, exigeRecorte bool, ignorar ...string) bool {
	fs := filtrosLidos(fo)
	for dim, n := range nomesCitados(f) {
		if !slices.Contains(ignorar, dim) && !slices.Contains(fs[dim], n) {
			return false
		}
	}
	recortes, pronome := 0, rePronomePessoa.MatchString(f)
	for k, vs := range fs {
		if slices.Contains(ignorar, k) {
			continue
		}
		recortes++
		dito := !slices.ContainsFunc(vs, func(v string) bool { return semPalavra(f, v) == f })
		if k == "responsaveis" && pronome {
			dito = len(vs) == 1 && semPalavra(pergunta, vs[0]) != pergunta
		}
		if !dito {
			return false
		}
	}
	if _, temResp := fs["responsaveis"]; pronome && !temResp {
		return false
	}
	return recortes > 0 || (!exigeRecorte && len(nomesCitados(f)) == 0 && !pronome)
}
