package automacao

import (
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// passa diz se o fato entra na regra: o filtro de fonte do gatilho e todas as condições (item 6).
func passa(cfg ConfigGatilho, condicoes []Condicao, conv conversa.Resumo, f gatilho.Fato) bool {
	if cfg.FonteID.Valid && cfg.FonteID != f.FonteID {
		return false
	}
	for _, c := range condicoes {
		if !casa(c, conv, f) {
			return false
		}
	}
	return true
}

// casa compara sem diferenciar maiúscula; em etiquetas, "é" é ter a etiqueta exata (nm-connect conditions.ts:31-39).
func casa(c Condicao, conv conversa.Resumo, f gatilho.Fato) bool {
	var valor string
	switch c.Campo {
	case "etiquetas":
		return casaEtiquetas(c, conv.Etiquetas)
	case "canal":
		valor = conv.Canal
	case "origem":
		valor = conv.Origem
	case "texto_mensagem":
		valor = f.Texto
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
