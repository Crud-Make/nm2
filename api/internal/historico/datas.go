package historico

import (
	"strings"
	"time"
	_ "time/tzdata" // o fuso America/Sao_Paulo não depende do sistema (padrão de agenda/agenda.go)
)

const (
	sufixoFuso      = " (America/Sao_Paulo)"
	layoutData      = "01/02/2006 03:04 PM"
	naoRetornado    = "não retornado pela origem."
	situacaoValido  = "valido"
	situacaoNulo    = "nulo"
	situacaoNaoData = "texto_nao_data"
)

var saoPaulo = carregarFuso()

func carregarFuso() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic("historico: fuso America/Sao_Paulo ausente: " + err.Error()) // tzdata embutido; não acontece
	}
	return loc
}

// lerData lê o texto do arquivo só no layout exato com o sufixo do fuso; qualquer outro texto (inclusive
// "não retornado pela origem.") devolve nil e fica só em *_texto. Nunca troca dia por mês nem supõe fuso.
func lerData(texto *string) *time.Time {
	if texto == nil || *texto == naoRetornado {
		return nil
	}
	resto, ok := strings.CutSuffix(*texto, sufixoFuso)
	if !ok {
		return nil
	}
	t, err := time.ParseInLocation(layoutData, resto, saoPaulo)
	if err != nil {
		return nil
	}
	return &t
}

// situacaoData classifica a lacuna de prazo e início: valido, nulo ou texto_nao_data.
func situacaoData(texto *string) string {
	switch {
	case texto == nil:
		return situacaoNulo
	case lerData(texto) != nil:
		return situacaoValido
	default:
		return situacaoNaoData
	}
}
