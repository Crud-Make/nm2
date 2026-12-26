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
		j := slices.IndexFunc(k.parcelas, func(p verba.Parcela) bool { return p.Rubrica == pago.Rubrica })
		if j < 0 {
			return erro(fmt.Sprintf("pagoTrct[%d].rubrica", i), "rubrica sem valor devido neste cálculo: "+pago.Rubrica)
		}
		p := k.parcelas[j]
		p.Descricao, p.Quantidade, p.Valor = "Pago no TRCT: "+p.Descricao, "", new(big.Rat).Neg(pago.Valor)
		k.parcela(p, natureza{p.Salarial, p.Tributavel, p.IncideFGTS})
	}
	return nil
}
