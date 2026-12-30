package segredo

import (
	"regexp"
	"strings"
)

var (
	// nomeDoCampo e valorDoCampo leem o campo personalizado como o ClickUp o exporta, com outras chaves no meio:
	// {"name":"PIN","type":"short_text","value":"0000"}.
	nomeDoCampo  = regexp.MustCompile(`(?i)\\*"(?:name|nome|campo|label|title|t[íi]tulo)\\*"\s*:\s*\\*"([^"\\]{1,80})\\*"`)
	valorDoCampo = regexp.MustCompile(`(?i)\\*"(?:value|valor)\\*"\s*:\s*(?:\\*"([^"\\]+)|(\d{4,}))`)
)

// trocarCampos troca o valor inteiro do campo cujo nome anuncia um segredo.
func trocarCampos(texto string) string {
	nomes := nomeDoCampo.FindAllStringSubmatchIndex(texto, -1)
	if nomes == nil {
		return texto
	}
	var b strings.Builder
	copiado := 0
	for i, m := range nomes {
		ate := len(texto)
		if i+1 < len(nomes) {
			ate = nomes[i+1][0]
		}
		if !NomeDeCredencial(texto[m[2]:m[3]]) {
			continue
		}
		v := valorDoCampo.FindStringSubmatchIndex(texto[m[1]:ate])
		if v == nil {
			continue
		}
		g := v[2:4]
		if g[0] < 0 {
			g = v[4:6]
		}
		de, fim := m[1]+g[0], m[1]+g[1]
		if ps := strings.Fields(texto[de:fim]); len(ps) == 0 || vazio.MatchString(ps[0]) || strings.Contains(ps[0], Marca) {
			continue
		}
		b.WriteString(texto[copiado:de])
		b.WriteString(Marca)
		copiado = fim
	}
	return b.String() + texto[copiado:]
}
