package processo

import (
	"strconv"
	"strings"
)

// ufs na ordem do CNJ (Resolução 65/2008, anexo): 01 = AC … 27 = TO.
var ufs = strings.Fields("AC AL AP AM BA CE DF ES GO MA MT MS MG PA PB PR PE PI RJ RN RS RO RR SC SE SP TO")

// tjmEstaduais: só MG, RS e SP têm Tribunal de Justiça Militar.
var tjmEstaduais = map[string]bool{"MG": true, "RS": true, "SP": true}

// Tribunal lê o tribunal dos campos J e TR do número (20 dígitos); o que não encaixa volta vazio, nunca um palpite
// (spec 026, cenário 2).
func Tribunal(numero string) string {
	if len(numero) != 20 {
		return ""
	}
	tr, err := strconv.Atoi(numero[14:16])
	if err != nil {
		return ""
	}
	uf := ""
	if tr >= 1 && tr <= len(ufs) {
		uf = ufs[tr-1]
	}
	switch numero[13] {
	case '1':
		return "STF"
	case '2':
		return "CNJ"
	case '3':
		return "STJ"
	case '4':
		return numerado("TRF", tr, 6)
	case '5':
		return superiorOu("TST", tr, numerado("TRT", tr, 24))
	case '6':
		return superiorOu("TSE", tr, prefixado("TRE-", uf))
	case '7':
		return "STM"
	case '8':
		return prefixado("TJ", uf)
	case '9':
		if tjmEstaduais[uf] {
			return "TJM-" + uf
		}
	}
	return ""
}

func numerado(sigla string, tr, maximo int) string {
	if tr < 1 || tr > maximo {
		return ""
	}
	return sigla + strconv.Itoa(tr)
}

func prefixado(sigla, uf string) string {
	if uf == "" {
		return ""
	}
	return sigla + uf
}

// superiorOu: TR 00 no segmento é o tribunal superior dele.
func superiorOu(superior string, tr int, regional string) string {
	if tr == 0 {
		return superior
	}
	return regional
}
