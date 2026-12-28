package fatos

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Rótulos da interpretação: são do código, nunca do modelo.
const (
	RotuloLeitura  = "Leitura:"
	RotuloSugestao = "Sugestão:"
)

// escrever monta o texto na ordem fixa da 036: fatos, frase das bases, interpretação, avisos e rodapé.
func (c *composicao) escrever(partes []Evidencia, campos []string, interp *Interpretacao) string {
	var fatos []string
	var mostradas []Evidencia
	for _, p := range partes {
		linhas := c.fatosDaParte(p, campos)
		if len(linhas) == 0 {
			c.anotar("parte_sem_fato", fmt.Sprint(p.N))
			continue
		}
		fatos = append(fatos, linhas...)
		if ganhaRodape(p) {
			mostradas = append(mostradas, p)
		}
	}
	if f := c.fraseBases(mostradas); f != "" {
		fatos = append(fatos, f)
	}
	blocos := []string{strings.Join(fatos, "\n")}
	if i := c.interpretacao(interp, mostradas); i != "" {
		blocos = append(blocos, i)
	}
	if a := avisosDas(mostradas); a != "" {
		blocos = append(blocos, a)
	}
	if len(mostradas) > 0 {
		blocos = append(blocos, rodape(mostradas, c.v, c.o.Admin))
	}
	return strings.Join(blocos, "\n\n")
}

// ganhaRodape: só a consulta com resultado ganha linha em "Fontes:"; recusa e ambiguidade não (035, item 6).
func ganhaRodape(e Evidencia) bool {
	return e.Recusa == nil && e.Tipo != TipoRecusa && e.Tipo != TipoAmbiguidade
}

// fatosDaParte formata a evidência e marca cada linha de fato com o [n] dela; a recusa e a ambiguidade não têm
// rodapé para onde o [n] aponte, e saem sem marca.
func (c *composicao) fatosDaParte(p Evidencia, campos []string) []string {
	var linhas []string
	for _, f := range c.o.Formatar(p, campos) {
		if f.Fonte != p.N {
			c.anotar("fato_de_outra_fonte", fmt.Sprintf("%d≠%d", f.Fonte, p.N))
		}
		texto := f.Texto
		if p.Recusa != nil {
			texto = c.recusaComBase(p, texto)
		}
		for _, l := range strings.Split(texto, "\n") {
			if l = strings.TrimSpace(l); l == "" {
				continue
			}
			if ganhaRodape(p) {
				l = marcarFonte(l, p.N)
			}
			linhas = append(linhas, l)
		}
	}
	return linhas
}

// marcarFonte põe " [n]" no fim da linha, antes do ponto ou dos dois-pontos finais, como nos exemplos da 036.
func marcarFonte(linha string, n int) string {
	marca := fmt.Sprintf(" [%d]", n)
	corpo := strings.TrimRight(linha, ".:")
	if strings.HasSuffix(corpo, marca) {
		return linha
	}
	return corpo + marca + linha[len(corpo):]
}

// recusaComBase garante a base na linha de sem informação, falha técnica ou chave desligada (a de permissão já tem
// a frase fixa do domínio, que diz o escopo).
func (c *composicao) recusaComBase(p Evidencia, texto string) string {
	frase := c.v.Bases[p.Base]
	if p.Recusa.Classe == RecusaSemPermissao || p.Base == "" || frase == "" {
		return texto
	}
	if strings.Contains(texto, frase) || (p.Recusa.Escopo != "" && strings.Contains(texto, p.Recusa.Escopo)) {
		return texto
	}
	corpo := strings.TrimRight(strings.TrimSpace(texto), ".")
	return corpo + " (" + frase + ")."
}

// fraseBases: duas bases com resultado na mesma resposta nunca se somam, e cada uma é dita pelo vocabulário.
func (c *composicao) fraseBases(mostradas []Evidencia) string {
	var bases []string
	for _, e := range mostradas {
		if e.Base != "" && !slices.Contains(bases, e.Base) {
			bases = append(bases, e.Base)
		}
	}
	if len(bases) < 2 {
		return ""
	}
	ditas := make([]string, len(bases))
	for i, b := range bases {
		ditas[i] = "o que há " + cmp.Or(c.v.Bases[b], "na base "+limparRodape(b))
	}
	abre := "As bases não se somam: "
	if len(bases) == 2 {
		abre = "As duas bases não se somam: "
	}
	return abre + juntarBases(ditas) + " são contagens separadas."
}

// interpretacao escreve a frase do modelo escolhido a partir da evidência Fonte, que tem de estar entre as mostradas
// (o [n] aponta para o rodapé); sem fato de consulta mostrado, sai. Pré-condição falha: omitida e anotada.
func (c *composicao) interpretacao(i *Interpretacao, mostradas []Evidencia) string {
	if i == nil {
		return ""
	}
	if len(mostradas) == 0 {
		c.anotar("interpretacao_removida", "sem fato de consulta mostrado")
		return ""
	}
	k := slices.IndexFunc(mostradas, func(e Evidencia) bool { return e.N == i.Fonte })
	if k < 0 {
		c.anotar("interpretacao_omitida", "fonte")
		return ""
	}
	linha, motivo := interpretar(*i, mostradas[k], c.v)
	if motivo != "" {
		c.anotar("interpretacao_omitida", motivo)
	}
	return linha
}

// avisosDas: os avisos das partes com rodapé, sem repetir, na ordem em que aparecem. O aviso é de uma evidência e
// sai como frase com o [n] dela: linha sem [n] seria um fato sem fonte.
func avisosDas(partes []Evidencia) string {
	var vistos, linhas []string
	for _, p := range partes {
		for _, a := range p.Avisos {
			if a = limparRodape(a); a != "" && !slices.Contains(vistos, a) {
				vistos = append(vistos, a)
				linhas = append(linhas, marcarFonte(maiuscula(strings.TrimRight(a, "."))+".", p.N))
			}
		}
	}
	return strings.Join(linhas, "\n")
}

func juntarBases(vs []string) string {
	if len(vs) < 2 {
		return strings.Join(vs, "")
	}
	return strings.Join(vs[:len(vs)-1], ", ") + " e " + vs[len(vs)-1]
}
