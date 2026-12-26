package jornada

import (
	"math/big"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// reforma é a vigência da Lei 13.467/2017 (11/11/2017); a competência 11/2017 já segue a regra nova.
var reforma = mes(2017*12 + 10)

// parcela monta uma parcela mensal salarial, com vencimento no 1º dia do mês seguinte (Súm. 381).
func parcelaMensal(m mes, rubrica, descricao, qtd string, valor *big.Rat, fundamento string) verba.Parcela {
	return verba.Parcela{Rubrica: rubrica, Descricao: descricao, Competencia: m.String(), Vencimento: (m + 1).inicio(),
		Quantidade: qtd, Valor: centavos(valor), Salarial: true, Tributavel: true, IncideFGTS: true, Fundamento: fundamento}
}

// mensais são as parcelas de uma competência.
func (p *pedido) mensais(ma mesApurado) []verba.Parcela {
	h := p.hora(ma.m)
	f50, f100, fn := fator(p.p50), fator(p.p100), fator(p.noturno.pct)
	heNot := p.fictas(ma.qHENot)
	not := p.fictas(ma.qNot)
	he50 := mul(h, f50, ma.q50)
	he100 := mul(h, f100, ma.q100)
	heN := mul(h, fn, f50, heNot)
	adN := mul(h, p.noturno.pct, fracao(1, 100), not)
	var out []verba.Parcela
	add := func(q *big.Rat, rub, desc string, v *big.Rat, fund string) {
		if !zero(v) {
			out = append(out, parcelaMensal(ma.m, rub, desc, horas(q), v, fund))
		}
	}
	add(ma.q50, "horas_extras_50", "Horas extras "+pct(p.p50), he50, "CF art. 7º XVI; CLT art. 59 §1º")
	add(ma.q100, "horas_extras_100", "Horas extras "+pct(p.p100)+" (domingos e feriados)", he100, "Lei 605/49 art. 9º; Súm. 146 TST")
	add(heNot, "horas_extras_noturnas", "Horas extras noturnas", heN, "CLT art. 73; OJ 97 SDI-1")
	add(not, "adicional_noturno", "Adicional noturno "+pct(p.noturno.pct), adN, p.noturno.fonte)
	if ma.uteis > 0 && ma.repousos > 0 {
		r := fracao(int64(ma.repousos), int64(ma.uteis))
		q := itoa64(int64(ma.repousos)) + "/" + itoa64(int64(ma.uteis)) + " dias"
		dsr := func(rub, desc string, v *big.Rat, fund string) {
			if !zero(v) {
				out = append(out, parcelaMensal(ma.m, rub, desc, q, mul(v, r), fund))
			}
		}
		dsr("dsr_horas_extras", "DSR sobre horas extras", soma(he50, he100, heN), "Súm. 172 TST; Lei 605/49 art. 7º")
		dsr("dsr_adicional_noturno", "DSR sobre adicional noturno", adN, "Súm. 60 I TST; Lei 605/49 art. 7º")
	}
	out = append(out, p.intervalo(ma, h, f50)...)
	return append(out, p.adicionaisDoMes(ma)...)
}

// intervalo é o intervalo intrajornada suprimido (CLT 71 §4º).
func (p *pedido) intervalo(ma mesApurado, h, f50 *big.Rat) []verba.Parcela {
	if ma.intervaloMin == 0 || ma.diasTrab == 0 {
		return nil
	}
	if ma.m < reforma {
		q := fracao(int64(ma.diasTrab)*int64(max(60, ma.intervaloMin)), 60)
		return []verba.Parcela{parcelaMensal(ma.m, "intervalo_intrajornada", "Intervalo intrajornada (hora integral)",
			horas(q), mul(h, f50, q), "CLT art. 71 §4º (redação anterior); Súm. 437 I e III TST")}
	}
	q := fracao(int64(ma.diasTrab)*int64(ma.intervaloMin), 60)
	x := parcelaMensal(ma.m, "intervalo_intrajornada", "Intervalo intrajornada suprimido", horas(q), mul(h, f50, q),
		"CLT art. 71 §4º (Lei 13.467/2017)")
	x.Salarial, x.Tributavel, x.IncideFGTS = false, false, false
	return []verba.Parcela{x}
}

// adicionaisDoMes são a insalubridade e a periculosidade do mês, pela fração de dias.
func (p *pedido) adicionaisDoMes(ma mesApurado) []verba.Parcela {
	var out []verba.Parcela
	for _, a := range []*adicional{p.insal, p.peric} {
		if a == nil {
			continue
		}
		f := fracaoDoMes(ma.m, a.de, a.ate)
		v := mul(p.valorAdicional(a, ma.m), f)
		if !zero(v) {
			out = append(out, parcelaMensal(ma.m, a.rubrica, a.rotulo, diasDe(f), v, a.fonte))
		}
	}
	return out
}

func pct(x *big.Rat) string { return trimDecimal(x.FloatString(2)) + "%" }

func diasDe(f *big.Rat) string { return trimDecimal(mul(f, rat(30)).FloatString(0)) + "/30 dias" }

// trimDecimal tira os zeros finais e troca o ponto pela vírgula.
func trimDecimal(s string) string {
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return strings.ReplaceAll(s, ".", ",")
}

// rescisao é a data-limite das verbas rescisórias (CLT 477 §6º).
func (p *pedido) rescisao() time.Time { return dia(p.c.Dispensa).AddDate(0, 0, 10) }
