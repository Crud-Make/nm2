package jornada

import (
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// multaFGTS é o percentual da multa por modalidade (Lei 8.036 art. 18 §§ 1º e 2º; CLT 484-A I "b").
var multaFGTS = map[string]int64{"sem_justa_causa": 40, "rescisao_indireta": 40, "rescisao_antecipada_prazo_empregador": 40,
	"acordo_484A": 20, "culpa_reciproca": 20}

// fgtsDigital é a primeira competência recolhida pelo FGTS Digital (02/2024, paga em 03/2024), desde a qual o
// depósito vence no dia 20 (Lei 14.438/2022 art. 19 I "b" 1); antes, dia 7.
var fgtsDigital = mes(2024*12 + 1)

type chaveFGTS struct {
	comp string
	venc time.Time
}

// vencimentoFGTS é a competência e o vencimento do depósito da parcela.
func (p *pedido) vencimentoFGTS(x verba.Parcela) chaveFGTS {
	if x.Vencimento.Equal(p.rescisao()) {
		return chaveFGTS{mesDe(p.c.Dispensa).String(), x.Vencimento}
	}
	m, _ := lerMes(strings.Replace(x.Competencia, "-13", "-12", 1))
	d := 7
	if m >= fgtsDigital {
		d = 20
	}
	return chaveFGTS{m.String(), (m + 1).inicio().AddDate(0, 0, d-1)}
}

// fgts são os depósitos de 8% sobre as parcelas com FGTS (Súm. 63) e a multa sobre eles.
func (p *pedido) fgts(ps []verba.Parcela) []verba.Parcela {
	bases := map[chaveFGTS]*big.Rat{}
	for _, x := range ps {
		if x.IncideFGTS {
			k := p.vencimentoFGTS(x)
			bases[k] = soma(bases[k], x.Valor)
		}
	}
	chaves := make([]chaveFGTS, 0, len(bases))
	for k := range bases {
		chaves = append(chaves, k)
	}
	sort.Slice(chaves, func(i, j int) bool { return chaves[i].venc.Before(chaves[j].venc) })
	var out []verba.Parcela
	total := new(big.Rat)
	for _, k := range chaves {
		v := centavos(mul(bases[k], fracao(8, 100)))
		total.Add(total, v)
		out = append(out, verba.Parcela{Rubrica: "fgts_jornada", Descricao: "FGTS 8% sobre as parcelas da jornada",
			Competencia: k.comp, Vencimento: k.venc, Quantidade: "8%", Valor: v, Fundamento: "Lei 8.036 art. 15; Súm. 63 TST"})
	}
	if pc, ok := multaFGTS[p.c.Modalidade]; ok && total.Sign() > 0 {
		out = append(out, verba.Parcela{Rubrica: "multa_fgts_jornada", Descricao: "Multa sobre o FGTS da jornada",
			Competencia: mesDe(p.c.Dispensa).String(), Vencimento: p.rescisao(), Quantidade: itoa64(pc) + "%",
			Valor: centavos(mul(total, fracao(pc, 100))), Fundamento: "Lei 8.036 art. 18 §§ 1º e 2º; CLT art. 484-A"})
	}
	return out
}
