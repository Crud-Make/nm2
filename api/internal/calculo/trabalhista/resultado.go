package trabalhista

import (
	"maps"
	"math/big"
	"slices"
	"strconv"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/liquidacao"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Avisos fixos: regra geral 7 e, sem os gabaritos do PJe-Calc (cenário 29), o de conferência.
const (
	avisoFixo        = "Cálculo elaborado com os critérios do quadro 'Critérios adotados'; confira antes de protocolar"
	avisoConferencia = "em conferência: sem gabarito do PJe-Calc"
)

var fundamentos = []string{
	"CLT, arts. 59, 71, 73, 130, 137, 146, 192, 193, 467, 477, 479, 484-A e 487",
	"CF, art. 7º, XIII, XVI, XVII e XXIX; Lei 12.506/2011; Lei 4.090/1962; Lei 8.036/1990, arts. 15 e 18",
	"STF, ADC 58/59; TST, E-ED-RR-713-03.2010.5.04.0029; Lei 14.905/2024; Res. CMN 5.171/2024",
	"Lei 8.212/1991, arts. 28 e 43; Lei 7.713/1988, art. 12-A; Súmula 368 TST; OJ 400 SDI-1",
}

// conta é o cálculo pronto para virar planilha.
type conta struct {
	p         pedido
	ps        []verba.Parcela
	liq       liquidacao.Resultado
	criterios []motor.Criterio // os da rescisão e da jornada
}

func (c conta) resultado() motor.Resultado {
	tabelas := []motor.Tabela{c.tabelaRescisorias()}
	if c.p.temJornada {
		tabelas = append(tabelas, c.tabelaMensal())
	}
	tabelas = append(tabelas, c.tabelaLiquidacao(), c.tabelaPrescritas(), c.tabelaINSS(), c.tabelaIRRF())
	return motor.Resultado{Tipo: tipoCalculo, VersaoRegras: versaoRegras, Titulo: "Rescisão e verbas trabalhistas",
		DataBase: c.p.contrato.DataCalculo.Format("2006-01-02"), Situacao: situacaoDoTipo, Resumo: c.resumo(),
		Tabelas: tabelas, Criterios: c.todosOsCriterios(), Indices: c.indices(), Avisos: c.avisos(),
		Fundamentos: slices.Clone(fundamentos)}
}

func (c conta) resumo() []motor.Item {
	t := c.liq.Totais
	item := func(chave, rotulo string, v *big.Rat) motor.Item {
		return motor.Item{Chave: chave, Rotulo: rotulo, Valor: moeda(v), Tipo: motor.ValorMoeda}
	}
	itens := []motor.Item{
		{Chave: "diasAviso", Rotulo: "Dias de aviso prévio (Lei 12.506/2011)", Valor: strconv.Itoa(c.p.contrato.DiasDeAviso),
			Tipo: motor.ValorDias},
		item("bruto", "Bruto atualizado", t.Bruto), item("inss", "INSS do empregado", t.INSS),
		item("irrf", "IRRF", t.IRRF), item("liquido", "Líquido do reclamante", t.Liquido),
		item("honorarios", "Honorários de sucumbência", t.Honorarios),
		{Chave: "total", Rotulo: "Total devido pela reclamada", Valor: moeda(t.Total), Tipo: motor.ValorMoeda, Destaque: true},
		item("prescrito", "Prescrito (nominal, fora do total)", t.Prescrito),
	}
	if c.liq.Patronal != nil {
		itens = append(itens, item("inssPatronal", "INSS patronal (informativo, fora do total)", c.liq.Patronal))
	}
	return itens
}

func (c conta) avisos() []string {
	out := []string{avisoFixo, avisoConferencia}
	for _, a := range c.liq.Avisos {
		if !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	if !c.liq.Totais.INSSAplicou && c.p.opcoes.DeduzirINSS {
		out = append(out, "O INSS do empregado não foi deduzido: falta tabela conferida para algum ano.")
	}
	return out
}

// indices: os da liquidação e, com insalubridade sobre o mínimo, o salário mínimo usado.
func (c conta) indices() []motor.Indice {
	out := slices.Clone(c.liq.Indices)
	sm := c.p.jornada.SalarioMinimo
	if len(sm) == 0 {
		return out
	}
	ind := motor.Indice{Serie: motor.SerieSalarioMinimo, Nome: "Salário mínimo", Codigo: "1619",
		Fonte: "Banco Central, SGS 1619"}
	for _, m := range slices.Sorted(maps.Keys(sm)) {
		ind.Valores = append(ind.Valores, motor.ValorDoMes{Mes: m, Valor: moeda(sm[m])})
	}
	return append(out, ind)
}
