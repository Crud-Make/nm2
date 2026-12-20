package previdenciario

import "math/big"

// Enquadramento do total (Lei 10.259/2001, art. 17).
const (
	enquadramentoRPV        = "RPV"
	enquadramentoPrecatorio = "precatório"
)

// honorarios é a base da Súmula 111 e o valor pelo percentual do título.
type honorarios struct {
	base, valor *big.Rat
}

// calcularHonorarios soma o total atualizado das parcelas não prescritas com competência anterior ao mês da
// sentença ou do acórdão (Súmula 111 STJ; Manual CJF 4.3.3, Notas 2 e 3) e aplica o percentual.
func calcularHonorarios(p pedido, linhas []linha, totais map[string]*big.Rat) *honorarios {
	if p.honorarios == nil {
		return nil
	}
	h := &honorarios{base: new(big.Rat)}
	marco := mesDe(p.marco)
	for _, l := range linhas {
		if !l.prescrita && l.ref < marco {
			h.base.Add(h.base, totais[l.competencia])
		}
	}
	h.valor = casas(vezes(h.base, new(big.Rat).Quo(p.honorarios, rat(100))), 2, p.truncar)
	return h
}

// rpv é o enquadramento do total do autor no teto de 60 salários mínimos do mês da conta.
type rpv struct {
	teto, requisitado, excedente *big.Rat
	enquadramento                string
}

// enquadrar compara o total ao teto (art. 17, §1º); acima dele é precatório, salvo renúncia ao excedente (§4º),
// em que a RPV fica no teto e o excedente é informado.
func enquadrar(total, salarioMinimo *big.Rat, renuncia bool) rpv {
	r := rpv{teto: vezes(salarioMinimo, rat(60)), requisitado: total, excedente: new(big.Rat)}
	switch {
	case total.Cmp(r.teto) <= 0:
		r.enquadramento = enquadramentoRPV
	case renuncia:
		r.enquadramento = enquadramentoRPV
		r.requisitado = r.teto
		r.excedente = new(big.Rat).Sub(total, r.teto)
	default:
		r.enquadramento = enquadramentoPrecatorio
	}
	return r
}
