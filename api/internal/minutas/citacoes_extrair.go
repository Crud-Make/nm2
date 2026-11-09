package minutas

import (
	"regexp"
	"strings"
)

// Tipos de citação (contrato, Citacao.tipo).
const (
	CitacaoLei            = "lei"
	CitacaoJurisprudencia = "jurisprudencia"
)

// citacao é uma citação achada no texto; norma vazia na lei = a norma não foi reconhecida.
type citacao struct {
	texto, tipo, norma, numero, aspas string
}

// janelaNorma é quanto depois do "art. N" a norma pode aparecer ("art. 5º, inciso X, da Constituição Federal").
const janelaNorma = 80

var (
	reArtigo = regexp.MustCompile(`(?i)\bart(?:igo|s?\.)\s*(\d+)(?:[º°o]\b|[º°])?(?:-([A-Z])\b)?`)
	reLeiNum = regexp.MustCompile(`(?i)\b(?:decreto-lei|lei)\s*(?:n[º°o.]*\s*)?(\d{1,2}\.?\d{3})\s*/\s*(\d{2,4})`)
	reAspas  = regexp.MustCompile(`^[^"“]{0,30}["“]([^"”]{10,})["”]`)
	reJuris  = regexp.MustCompile(`(?i)\b(?:s[úu]mula(?:\s+vinculante)?\s+(?:n[º°o.]*\s*)?\d+(?:\s+do\s+(?:stf|stj|tst))?|(?:(?:agrg|agint|edcl)\s+no\s+)?(?:aresp|resp|rhc|re|hc|ms|adi|adpf|rcl)\s+(?:n[º°o.]*\s*)?\d[\d.]*(?:/[a-z]{2}\b)?)`)
	reBranco = regexp.MustCompile(`\s+`)
)

// nomesNorma leva o nome, a sigla ou o número da lei ao apelido do acervo (migration 0113); o mais longo vem antes.
var nomesNorma = []struct {
	re      *regexp.Regexp
	apelido string
}{
	{regexp.MustCompile(`(?i)c[óo]digo de processo civil|\bcpc\b`), "CPC"},
	{regexp.MustCompile(`(?i)c[óo]digo de processo penal|\bcpp\b`), "CPP"},
	{regexp.MustCompile(`(?i)c[óo]digo de defesa do consumidor|\bcdc\b`), "CDC"},
	{regexp.MustCompile(`(?i)c[óo]digo civil|\bcc\b`), "Código Civil"},
	{regexp.MustCompile(`(?i)c[óo]digo penal|\bcp\b`), "Código Penal"},
	{regexp.MustCompile(`(?i)consolida[çc][ãa]o das leis do trabalho|\bclt\b`), "CLT"},
	{regexp.MustCompile(`(?i)constitui[çc][ãa]o (?:federal|da rep[úu]blica)|\bcf(?:/88)?\b|\bcrfb(?:/88)?\b`), "CF/88"},
	{regexp.MustCompile(`(?i)estatuto da crian[çc]a e do adolescente|\beca\b`), "ECA"},
}

// leisPorNumero leva o número da lei ao apelido; lei de fora da tabela não está no acervo.
var leisPorNumero = map[string]string{
	"10406": "Código Civil", "13105": "CPC", "8078": "CDC", "5452": "CLT", "8213": "Lei 8.213/91",
	"8212": "Lei 8.212/91", "2848": "Código Penal", "3689": "CPP", "8069": "ECA",
}

// extrairCitacoes acha as citações de lei e de jurisprudência de um parágrafo, na ordem.
func extrairCitacoes(texto string) []citacao {
	var achadas []citacao
	for _, g := range reArtigo.FindAllStringSubmatchIndex(texto, -1) {
		numero := "Art. " + texto[g[2]:g[3]]
		if g[4] >= 0 {
			numero += "-" + strings.ToUpper(texto[g[4]:g[5]])
		}
		c := citacao{tipo: CitacaoLei, numero: numero, texto: texto[g[0]:g[1]]}
		if norma, fim, ok := normaNaJanela(texto[g[1]:min(len(texto), g[1]+janelaNorma)]); ok {
			c.norma, c.texto = norma, texto[g[0]:g[1]+fim]
			if a := reAspas.FindStringSubmatch(texto[g[1]+fim:]); a != nil {
				c.aspas = a[1]
			}
		}
		achadas = append(achadas, c)
	}
	for _, s := range reJuris.FindAllString(texto, -1) {
		achadas = append(achadas, citacao{tipo: CitacaoJurisprudencia, texto: s})
	}
	return achadas
}

// normaNaJanela acha a primeira norma depois do artigo, antes do fim da frase; devolve o apelido e onde termina.
func normaNaJanela(janela string) (string, int, bool) {
	if i := strings.IndexAny(janela, ";\n"); i >= 0 {
		janela = janela[:i]
	}
	melhor, fim, achou := len(janela), 0, false
	apelido := ""
	for _, n := range nomesNorma {
		if l := n.re.FindStringIndex(janela); l != nil && l[0] < melhor {
			melhor, fim, apelido, achou = l[0], l[1], n.apelido, true
		}
	}
	if l := reLeiNum.FindStringSubmatchIndex(janela); l != nil && l[0] < melhor {
		numero := strings.ReplaceAll(janela[l[2]:l[3]], ".", "")
		apelido, achou = leisPorNumero[numero], true
		fim = l[1]
		if apelido == "" {
			apelido = "Lei " + janela[l[2]:l[3]] + "/" + janela[l[4]:l[5]]
		}
	}
	return apelido, fim, achou
}

// normalizado é o texto para comparar: minúsculo e com espaço simples.
func normalizado(s string) string {
	return strings.TrimSpace(reBranco.ReplaceAllString(strings.ToLower(s), " "))
}
