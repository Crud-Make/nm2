package fatos

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
)

// TituloFontes abre o rodapé, que o código escreve e o modelo nunca.
const TituloFontes = "Fontes:"

// fusoRodape é o horário de Brasília, sem horário de verão desde 2019 (o mesmo de registros/colher.go).
var fusoRodape = time.FixedZone("BRT", -3*60*60)

// rodape escreve "Fontes:" e uma linha por evidência mostrada, com o [n] dela, no formato de registros/rastreio.go.
func rodape(mostradas []Evidencia, v Vocabulario, admin bool) string {
	linhas := []string{TituloFontes}
	for _, e := range mostradas {
		linhas = append(linhas, fmt.Sprintf("[%d] %s", e.N, linhaFonte(e, v, admin)))
	}
	return strings.Join(linhas, "\n")
}

// linhaFonte: ferramenta · base · filtros · agrupamento · total · validação · sha (só admin) · assinatura. Valores
// saem marcados "só nomes", sem total. A base sai pelo nome curto do vocabulário ("base atual"), como no rodapé de
// registros/rastreio.go (a 036 manda o rodapé ficar igual).
func linhaFonte(e Evidencia, v Vocabulario, admin bool) string {
	partes := []string{limparRodape(e.Ferramenta)}
	if e.Base != "" {
		partes = append(partes, limparRodape(nomeBase(v, e.Base)))
	}
	if e.Tipo == TipoValores {
		partes = append(partes, "só nomes")
	} else {
		partes = append(partes, "filtros: "+filtrosRodape(e.Filtros))
		if e.Agrupamento != "" {
			partes = append(partes, "agrupado por "+limparRodape(e.Agrupamento))
		}
		if e.Total != nil {
			partes = append(partes, fmt.Sprintf("total %d", *e.Total))
		}
	}
	if f := e.Fotografia; f != nil {
		if f.ValidadaEm != nil {
			partes = append(partes, "fotografia validada em "+f.ValidadaEm.In(fusoRodape).Format("02/01/2006"))
		}
		if admin && f.Sha256 != "" {
			partes = append(partes, "fotografia "+curtoRodape(f.Sha256))
		}
	}
	if e.Assinatura != "" {
		partes = append(partes, "assinatura "+curtoRodape(e.Assinatura))
	}
	return strings.Join(partes, " · ")
}

// filtrosRodape escreve dimensão=valor em ordem de dimensão, separados por "; "; valores separados por ", ".
func filtrosRodape(fs []Filtro) string {
	ordenados := slices.Clone(fs)
	slices.SortStableFunc(ordenados, func(a, b Filtro) int { return strings.Compare(a.Dimensao, b.Dimensao) })
	var partes []string
	for _, f := range ordenados {
		var vs []string
		for _, v := range f.Valores {
			if v = limparRodape(v); v != "" {
				vs = append(vs, v)
			}
		}
		if len(vs) > 0 {
			partes = append(partes, limparRodape(f.Dimensao)+"="+strings.Join(vs, ", "))
		}
	}
	if len(partes) == 0 {
		return "sem filtros"
	}
	return strings.Join(partes, "; ")
}

// limparRodape tira o que forjaria linha ou campo do rodapé: controle vira espaço, "·" vira hífen, colchete vira
// parêntese (o mesmo que limpo, de registros/rastreio.go).
func limparRodape(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(strings.NewReplacer("·", "-", "[", "(", "]", ")").Replace(s)), " ")
}

func curtoRodape(h string) string {
	h = strings.ToLower(h)
	if len(h) > 12 {
		return h[:12]
	}
	return h
}
