package automacao

import (
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// alvo é o que as condições olham: a conversa na hora do evento, a fonte do lead e o texto da mensagem.
type alvo struct {
	Canal, Origem, Texto string
	Etiquetas            []string
	FonteID              pgtype.UUID
}

// passa diz se o alvo entra na regra: o filtro de fonte do gatilho e todas as condições (item 6).
func passa(cfg ConfigGatilho, condicoes []Condicao, a alvo) bool {
	if cfg.FonteID.Valid && cfg.FonteID != a.FonteID {
		return false
	}
	for _, c := range condicoes {
		if !casa(c, a) {
			return false
		}
	}
	return true
}

// olhaTexto diz se alguma condição precisa do texto da mensagem, que só é lido nesse caso.
func olhaTexto(condicoes []Condicao) bool {
	return slices.ContainsFunc(condicoes, func(c Condicao) bool { return c.Campo == "texto_mensagem" })
}

// casa compara sem diferenciar maiúscula; em etiquetas, "é" é ter a etiqueta exata (nm-connect conditions.ts:31-39).
func casa(c Condicao, a alvo) bool {
	var valor string
	switch c.Campo {
	case "etiquetas":
		return casaEtiquetas(c, a.Etiquetas)
	case "canal":
		valor = a.Canal
	case "origem":
		valor = a.Origem
	case "texto_mensagem":
		valor = a.Texto
	}
	switch c.Operador {
	case "e":
		return strings.EqualFold(valor, c.Valor)
	case "nao_e":
		return !strings.EqualFold(valor, c.Valor)
	}
	return strings.Contains(strings.ToLower(valor), strings.ToLower(c.Valor))
}

func casaEtiquetas(c Condicao, etiquetas []string) bool {
	switch c.Operador {
	case "e":
		return slices.Contains(etiquetas, c.Valor)
	case "nao_e":
		return !slices.Contains(etiquetas, c.Valor)
	}
	return slices.ContainsFunc(etiquetas, func(e string) bool {
		return strings.Contains(strings.ToLower(e), strings.ToLower(c.Valor))
	})
}
