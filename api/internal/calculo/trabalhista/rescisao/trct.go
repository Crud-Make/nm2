package rescisao

import (
	"fmt"
	"math/big"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// trct abate o que o termo de rescisão já pagou nas rubricas, em linha negativa da mesma rubrica, com a competência,
// o vencimento e a natureza da primeira parcela dela (a soma por rubrica é a diferença devida).
func (k *calculo) trct(rubricas ...string) error {
	for i, pago := range k.e.PagoTRCT {
		if !slices.Contains(rubricas, pago.Rubrica) || pago.Valor.Sign() == 0 {
			continue
		}
		var cobraveis, prescritas []verba.Parcela
		aberto := new(big.Rat)
		for _, p := range k.parcelas {
			switch {
			case p.Rubrica != pago.Rubrica:
			case k.prescrita(p):
				prescritas = append(prescritas, p)
			default:
				cobraveis = append(cobraveis, p)
				aberto.Add(aberto, p.Valor)
			}
		}
		switch {
		case len(cobraveis)+len(prescritas) == 0:
			return erro(fmt.Sprintf("pagoTrct[%d].rubrica", i), "rubrica sem valor devido neste cálculo: "+pago.Rubrica)
		case len(prescritas) == 0:
			k.pagoNoTRCT(cobraveis[0], pago.Valor)
		case len(cobraveis) == 0:
			k.pagoNoTRCT(prescritas[0], pago.Valor)
		case pago.Valor.Cmp(aberto) <= 0:
			k.pagoNoTRCT(cobraveis[0], pago.Valor)
		default: // quita primeiro as férias que ainda podem ser cobradas; o que passar delas é das prescritas
			k.pagoNoTRCT(cobraveis[0], aberto)
			k.pagoNoTRCT(prescritas[0], new(big.Rat).Sub(pago.Valor, aberto))
		}
	}
	return nil
}

// pagoNoTRCT lança a linha negativa do valor pago, com a prescrição e a natureza da parcela que ele quita.
func (k *calculo) pagoNoTRCT(p verba.Parcela, valor *big.Rat) {
	p.Descricao, p.Quantidade, p.Valor = "Pago no TRCT: "+p.Descricao, "", new(big.Rat).Neg(valor)
	k.parcela(p, natureza{p.Salarial, p.Tributavel, p.IncideFGTS})
}
