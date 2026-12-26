package liquidacao

import (
	"math/big"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// aliquotaPatronal é a cota do empregador sobre a folha (Lei 8.212 art. 22 I); RAT e terceiros ficam de fora.
var aliquotaPatronal = big.NewRat(20, 1)

// fechar monta as parcelas do resultado, os totais, os honorários e a cota patronal informativa.
func fechar(r *Resultado, c verba.Contrato, ls []linha, o Opcoes) {
	t := &r.Totais
	t.Prescrito = new(big.Rat)
	folha := new(big.Rat)
	for i, l := range ls {
		if l.prescrita {
			t.Prescrito.Add(t.Prescrito, l.p.Valor)
		}
		if l.salarial() {
			folha.Add(folha, l.total)
		}
		t.INSS.Add(t.INSS, l.inss)
		t.IRRF.Add(t.IRRF, l.irrf)
		r.Parcelas = append(r.Parcelas, Liquidada{Parcela: i, Nominal: l.p.Valor, Fator: l.fator, Corrigido: l.corrigido,
			Correcao: correcaoDe(l), Juros: l.juros, Total: l.total, INSS: l.inss, IRRF: l.irrf, Prescrita: l.prescrita, Motivo: l.motivo})
	}
	t.Liquido = menos(menos(t.Bruto, t.INSS), t.IRRF)
	// OJ 348 da SDI-1: os honorários incidem sobre o líquido da condenação sem deduzir os descontos fiscais e previdenciários
	t.Honorarios = centavos(pct(t.Bruto, o.HonorariosPercentual))
	t.Total = soma(t.Liquido, t.Honorarios)
	switch {
	case o.INSSPatronal == PatronalOmitir:
	case c.SimplesNacional:
		r.Avisos = append(r.Avisos, "cota patronal do INSS não apurada: empregador no Simples Nacional")
	default:
		r.Patronal = centavos(pct(folha, aliquotaPatronal))
		r.Avisos = append(r.Avisos, "cota patronal do INSS só informativa: 20% sobre as parcelas salariais atualizadas; RAT e terceiros não incluídos")
	}
}

func correcaoDe(l linha) *big.Rat {
	if l.prescrita {
		return new(big.Rat)
	}
	return menos(l.corrigido, l.p.Valor)
}
