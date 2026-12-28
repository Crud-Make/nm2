package execucao

import (
	"fmt"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Aviso fixo da regra geral 7, com o acréscimo do criminal.
const (
	avisoFixo     = "Cálculo elaborado com os critérios do quadro 'Critérios adotados'; confira antes de protocolar"
	avisoCriminal = "Requisitos subjetivos (comportamento, exame criminológico) não avaliados."
)

var fundamentos = []string{
	"CF art. 5º, XL; CP arts. 2º, 10, 11, 42, 75, 83 e 84",
	"LEP arts. 111, 112, 122, 123, 126 a 128 e 131 (red. Leis 13.964/2019, 14.843/2024, 14.994/2024, 15.358/2026 e 15.402/2026)",
	"Lei 8.072/1990, art. 2º, §2º (red. Lei 11.464/2007)",
	"STJ Temas 1.084 e 1.354; Súmulas 40, 441, 471, 491 e 534 STJ; Súmula 715 STF; SV 26",
	"Res. CNJ 391/2021; ADIs 7966 a 7969 (STF, 15/12/2026)",
}

var nomeModo = map[string]string{modoCalendario: "calendário (CP arts. 10 e 11)", modoDias: "dias corridos (365/30)"}

func montar(c, conferencia conta) motor.Resultado {
	return motor.Resultado{Tipo: tipoCalculo, VersaoRegras: versaoRegras, Titulo: "Execução penal: datas previstas",
		DataBase: formatar(c.p.hoje), Situacao: situacaoDoTipo, Resumo: c.resumo(),
		Tabelas: []motor.Tabela{c.tabelaDatas("datas", "Datas"),
			conferencia.tabelaDatas("conferencia", "Conferência: "+nomeModo[conferencia.modo]),
			c.tabelaCondenacoes(), tabelaVersoes(c.escolhas)},
		Criterios: c.criterios(), Indices: []motor.Indice{}, Avisos: c.avisos(),
		Fundamentos: slices.Clone(fundamentos)}
}

func (c conta) resumo() []motor.Item {
	dias := func(chave, rotulo string, n int) motor.Item {
		return motor.Item{Chave: chave, Rotulo: rotulo, Valor: itoa(n), Tipo: motor.ValorDias}
	}
	perdas := 0
	for _, x := range c.cred.perdas {
		perdas += x
	}
	itens := []motor.Item{
		{Chave: "penaTotal", Rotulo: "Pena total unificada", Valor: c.penaTotal(), Tipo: motor.ValorTexto},
		{Chave: "condenacoes", Rotulo: "Condenações", Valor: itoa(len(c.p.condenacoes)), Tipo: motor.ValorInteiro},
		dias("detracao", "Detração", c.cred.detracao), dias("remicao", "Remição", c.cred.remicao),
		dias("perdaRemicao", "Remição perdida por falta grave", perdas),
		{Chave: "regimePelaSoma", Rotulo: "Regime pela soma (CP art. 33, §2º)", Valor: c.regimePelaSoma(),
			Tipo: motor.ValorTexto},
		{Chave: "limiteArt75", Rotulo: "Limite de cumprimento (CP art. 75)", Valor: itoa(c.anosLimite) + " anos",
			Tipo: motor.ValorTexto},
		{Chave: "modoDeContagem", Rotulo: "Contagem", Valor: nomeModo[c.modo], Tipo: motor.ValorTexto},
	}
	if st, ok := c.status(); ok {
		itens = append(itens, st)
	}
	for _, e := range c.eventos {
		if !e.data.IsZero() {
			itens = append(itens, motor.Item{Chave: e.chave, Rotulo: e.nome, Valor: formatar(e.data), Tipo: motor.ValorData,
				Destaque: e.chave == "progressao1" || e.chave == "termino"})
		}
	}
	return itens
}

// penaTotal soma anos, meses e dias das condenações, sem converter (12 meses viram 1 ano).
func (c conta) penaTotal() string {
	var a, m, d int
	for _, x := range c.p.condenacoes {
		a, m, d = a+x.anos, m+x.meses, d+x.dias
	}
	return fmt.Sprintf("%d anos, %d meses e %d dias", a+m/12, m%12, d)
}

// regimePelaSoma é o texto do CP 33 §2º sobre a soma menos a detração (CPP 387 §2º); a Súmula 269 STJ fica ao juiz.
func (c conta) regimePelaSoma() string {
	var q quantidade
	reincidente := false
	for _, x := range c.p.condenacoes {
		q = q.mais(pena(modoCalendario, x.anos, x.meses, x.dias))
		reincidente = reincidente || !x.perfil.primario()
	}
	t := q.peso() - int64(c.cred.detracao)
	switch {
	case t > 8*360 || reincidente:
		return regimeFechado
	case t > 4*360:
		return regimeSemiaberto
	}
	return regimeAberto
}

func (c conta) avisos() []string {
	out := []string{avisoFixo, avisoCriminal}
	if c.modo == modoDias {
		out = append(out, "A contagem em dias corridos (365/30) não foi conferida no método oficial do SEEU.")
	}
	if len(c.p.fugas) > 0 {
		out = append(out, "A fuga é falta grave (LEP art. 50, II): lance-a também em faltas graves, se reconhecida.")
	}
	if n := len(c.p.remicoes); n > 0 && len(c.p.faltas) > 0 && c.p.remicoes[n-1].data.After(c.p.faltas[0].data) {
		out = append(out, "A remição posterior à falta grave conta inteira como pena cumprida (LEP art. 128). Se o trabalho ou o "+
			"estudo é anterior à falta, lance a data em que foi feito: ele entra na perda de até 1/3 (STJ, REsp 1.517.936).")
	}
	if c.limitado {
		out = append(out, "O término foi limitado pelo art. 75 do CP; progressões e livramento seguem a pena total.")
	}
	return out
}
