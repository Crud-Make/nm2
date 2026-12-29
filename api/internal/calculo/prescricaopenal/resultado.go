package prescricaopenal

import (
	"slices"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Aviso fixo da regra geral 7 da spec 094, com o acréscimo do criminal.
const (
	avisoFixo     = "Cálculo elaborado com os critérios do quadro 'Critérios adotados'; confira antes de protocolar"
	avisoCriminal = "Requisitos subjetivos (comportamento, exame criminológico) não avaliados"
)

var fundamentos = []string{
	"CP arts. 10, 109 a 119 (Decreto-Lei 2.848/1940, parte geral da Lei 7.209/1984)",
	"Lei 12.234/2010 (art. 109, VI, e art. 110, §1º); Leis 12.650/2012 e 14.344/2022 (art. 111, V); Lei 15.160/2025 (art. 115)",
	"Súmula 497 STF; Súmulas 220, 415 e 438 STJ",
	"STF: Tema 788 (ARE 848.107), Tema 438 (RE 600.851), HC 176.473",
	"CPP art. 366 (suspensão com a citação por edital)",
}

// planilha junta o pedido e as espécies contadas para montar o Resultado.
type planilha struct {
	p        pedido
	especies []especie
}

func (pl planilha) resultado() motor.Resultado {
	return motor.Resultado{Tipo: tipoCalculo, VersaoRegras: versaoRegras, Titulo: "Prescrição penal",
		DataBase: pl.p.referencia.Format(time.DateOnly), Situacao: "pronto", Resumo: pl.resumo(),
		Tabelas:   []motor.Tabela{pl.tabelaPrazos(), pl.tabelaIntervalos(), tabelaArt109()},
		Criterios: pl.criterios(), Indices: []motor.Indice{}, Avisos: pl.avisos(), Fundamentos: slices.Clone(fundamentos)}
}

// situacao resume uma espécie no formato que a tela lê ("Consumada em AAAA-MM-DD" ou "Não consumada; próxima data
// AAAA-MM-DD"): o texto, a data que importa (consumação ou próxima) e se consumou.
func (e especie) situacao() (string, time.Time, bool) {
	if e.motivo != "" {
		return "Não calculada: " + e.motivo, time.Time{}, false
	}
	cond := ""
	if e.condicao != "" {
		cond = " (" + e.condicao + ")"
	}
	for _, i := range e.intervalos {
		if i.prescreve {
			return "Consumada em " + isoTexto(i.c.fim) + cond, i.c.fim, true
		}
	}
	u := e.intervalos[len(e.intervalos)-1]
	switch {
	case u.aberto && u.c.aberta:
		return "Não consumada; prazo suspenso, sem data de retomada" + cond, time.Time{}, false
	case u.aberto:
		return "Não consumada; próxima data " + isoTexto(u.c.fim) + cond, u.c.fim, false
	}
	return "Não consumada; contagem encerrada em " + isoTexto(u.ate.data) + " (" + u.ate.nome + ")" + cond, time.Time{}, false
}

func isoTexto(d time.Time) string { return d.Format(time.DateOnly) }

// resumo: "status" é a situação geral (a consumação mais antiga ou, sem ela, a próxima data); depois, uma linha por
// espécie.
func (pl planilha) resumo() []motor.Item {
	var consumada, proxima time.Time
	nomeConsumada, nomeProxima := "", ""
	var itens []motor.Item
	for _, e := range pl.especies {
		texto, d, ok := e.situacao()
		itens = append(itens, motor.Item{Chave: e.chave, Rotulo: e.nome, Valor: texto, Tipo: motor.ValorTexto})
		switch {
		case ok && (consumada.IsZero() || d.Before(consumada)):
			consumada, nomeConsumada = d, e.nome
		case !ok && !d.IsZero() && (proxima.IsZero() || d.Before(proxima)):
			proxima, nomeProxima = d, e.nome
		}
	}
	geral := "Não consumada"
	switch {
	case !consumada.IsZero():
		geral = "Consumada em " + isoTexto(consumada) + " (" + nomeConsumada + ")"
	case !proxima.IsZero():
		geral = "Não consumada; próxima data " + isoTexto(proxima) + " (" + nomeProxima + ")"
	}
	status := motor.Item{Chave: "status", Rotulo: "Prescrição", Valor: geral, Tipo: motor.ValorTexto, Destaque: true}
	return append([]motor.Item{status}, itens...)
}

func (pl planilha) avisos() []string {
	out := []string{avisoFixo, avisoCriminal}
	if a, ok := avisoNatureza(pl.p); ok {
		out = append(out, a)
	}
	for _, e := range pl.especies {
		if a := e.nome + ": " + e.condicao; e.condicao != "" {
			out = append(out, a)
		}
	}
	return out
}
