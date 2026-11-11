package calculo

import (
	"fmt"
	"maps"
	"slices"
)

const (
	avisoPrecatorio = "O total passa do teto da RPV. Vai por precatório, salvo renúncia expressa ao que exceder 60 " +
		"salários mínimos."
	avisoSemCitacao = "Planilha para instruir a petição inicial: não há juros de mora, porque eles só correm da " +
		"citação válida (Súmula 204 do STJ)."
	avisoConferir = "Conferir antes de anexar. O cálculo segue os índices oficiais do Banco Central e a jurisprudência " +
		"dominante, mas o critério aplicado ao caso é decisão do advogado."
)

// salarioMinimo é o informado ou, sem ele, o último da série (spec 035, item 12); série vazia é ErrSemIndices.
func salarioMinimo(e EntradaAtrasados, s Series) (int64, error) {
	if e.SalarioMinimoCentavos > 0 {
		return e.SalarioMinimoCentavos, nil
	}
	serie := s[indiceSalarioMinimo]
	if len(serie) == 0 {
		return 0, ErrSemIndices
	}
	return centavos(produto(serie[slices.Max(slices.Collect(maps.Keys(serie)))], rat(100))), nil
}

// fechar soma as linhas não prescritas e enquadra em RPV (60 mínimos) ou precatório (A14-A16).
func (c *conta) fechar(parcelas []Parcela, minimo int64) ResultadoAtrasados {
	r := ResultadoAtrasados{Parcelas: parcelas, JaRecebidoCentavos: c.e.JaRecebidoCentavos, TetoRPVCentavos: 60 * minimo,
		IndicesAte: competenciaDe(c.e.DataFinal).String(), Avisos: []string{}}
	for _, p := range parcelas {
		if p.Prescrita {
			r.QuantasPrescritas++
			r.ValorPrescritoCentavos += p.ValorOriginalCentavos
			continue
		}
		r.SomaOriginalCentavos += p.ValorOriginalCentavos
		r.SomaCorrecaoCentavos += p.CorrecaoCentavos
		r.SomaJurosCentavos += p.JurosCentavos
	}
	r.TotalBrutoCentavos = r.SomaOriginalCentavos + r.SomaCorrecaoCentavos + r.SomaJurosCentavos
	r.TotalDevidoCentavos = max(r.TotalBrutoCentavos-c.e.JaRecebidoCentavos, 0)
	r.Enquadramento = "rpv"
	if r.QuantasPrescritas > 0 {
		r.Avisos = append(r.Avisos, fmt.Sprintf("%d parcelas foram cortadas pela prescrição de cinco anos contada do "+
			"ajuizamento (Lei 8.213/91, art. 103, parágrafo único).", r.QuantasPrescritas))
	}
	if r.TotalDevidoCentavos > r.TetoRPVCentavos {
		r.Enquadramento = "precatorio"
		r.Avisos = append(r.Avisos, avisoPrecatorio)
	}
	if c.e.DataCitacao == nil {
		r.Avisos = append(r.Avisos, avisoSemCitacao)
	}
	r.Avisos = append(r.Avisos, avisoConferir)
	r.Fundamentos = c.fundamentos()
	return r
}

func (c *conta) fundamentos() []string {
	reajuste := "Reajuste das parcelas: Lei 8.213/91, art. 41-A (INPC)"
	if c.e.NoSalarioMinimo {
		reajuste = "Reajuste das parcelas: benefício no piso, pela variação do salário mínimo de janeiro de cada ano"
	}
	juros := "Juros de mora não incluídos: correm a partir da citação válida (Súmula 204 do STJ)"
	if c.e.DataCitacao != nil {
		juros = "Juros a partir da citação: Súmula 204 do STJ, simples, sobre o valor corrigido pelo INPC até 30/11/2021"
	}
	return []string{
		reajuste,
		"Abono anual (13º): Lei 8.213/91, art. 40",
		"Prescrição quinquenal: Lei 8.213/91, art. 103, parágrafo único, e Súmula 85 do STJ",
		"Correção até 30/11/2021: INPC (Tema 905 do STJ, matéria previdenciária)",
		"Juros até 29/06/2009: 1% ao mês. De 30/06/2009 a 08/12/2021: poupança (Lei 11.960/2009)",
		juros,
		"Desde 09/12/2021: SELIC como índice único (EC 113/2021, art. 3º)",
		"Teto da RPV: 60 salários mínimos (Lei 10.259/2001, art. 17, § 1º)",
		"Arredondamento: cada valor da linha ao centavo, meio para cima; os totais somam as linhas",
	}
}
