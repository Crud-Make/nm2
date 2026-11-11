package tarefa

import (
	"unicode/utf8"
)

// Config da 055-D2: datas do Calendário e do Gantt, escala e o rodapé da Tabela.

var (
	escalasVisualizacao = conjunto("dia", "semana", "mes")
	calculosTabela      = conjunto("soma", "media", "contagem")
)

// conferirD2 confere datas (fixas em inicio e prazo), escala e calculos (até 30 colunas, soma|media|contagem).
func conferirD2(cfg ConfigVisualizacao) error {
	if d := cfg.Datas; d != nil {
		if d.Inicio != "" && d.Inicio != "inicio" {
			return erroConfig("datas.inicio", tituloConfigInvalida)
		}
		if d.Fim != "" && d.Fim != "prazo" {
			return erroConfig("datas.fim", tituloConfigInvalida)
		}
	}
	if cfg.Escala != "" && !escalasVisualizacao[cfg.Escala] {
		return erroConfig("escala", tituloConfigInvalida)
	}
	if len(cfg.Calculos) > 30 {
		return erroConfig("calculos", "Até 30 itens")
	}
	for coluna, calc := range cfg.Calculos {
		if coluna == "" || utf8.RuneCountInString(coluna) > 100 || temNUL(coluna) || !calculosTabela[calc] {
			return erroConfig("calculos", tituloConfigInvalida)
		}
	}
	return nil
}
