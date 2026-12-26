package liquidacao

import (
	"math/big"
	"strings"
)

// faixa é um degrau de tabela progressiva: até o limite (nil = sem limite), alíquota em % e parcela a deduzir.
type faixa struct{ ate, aliquota, deduzir *big.Rat }

// tabelaINSS é a tabela do empregado de uma vigência (competências de até ate, aaaa-mm); o teto é o limite da última faixa.
type tabelaINSS struct {
	de, ate string
	faixas  []faixa
	fonte   string
	unica   bool // até fev./2020: a alíquota da faixa vale sobre o total, sem progressão
}

// tabelaIRRF é a tabela mensal do IR de uma vigência (mês do pagamento, aaaa-mm).
type tabelaIRRF struct {
	de, ate    string
	faixas     []faixa
	dependente *big.Rat // dedução mensal por dependente
	fonte      string
	redutor    bool // redução do imposto mensal do art. 3º-A da Lei 9.250 (Lei 15.270/2025)
}

// inssDa acha a tabela da competência; o 13º (aaaa-13) usa a de dezembro.
func inssDa(competencia string) (tabelaINSS, bool) {
	m := strings.Replace(competencia, "-13", "-12", 1)
	for _, t := range tabelasINSS {
		if m >= t.de && m <= t.ate {
			return t, true
		}
	}
	return tabelaINSS{}, false
}

// irrfDe acha a tabela do mês do pagamento.
func irrfDe(m string) (tabelaIRRF, bool) {
	for _, t := range tabelasIRRF {
		if m >= t.de && m <= t.ate {
			return t, true
		}
	}
	return tabelaIRRF{}, false
}

// progressivo soma cada faixa até a base (contribuição do empregado, EC 103/2019 art. 28); acima do teto não incide.
func (t tabelaINSS) progressivo(base *big.Rat) *big.Rat {
	if t.unica {
		for _, f := range t.faixas {
			if base.Cmp(f.ate) <= 0 {
				return pct(base, f.aliquota)
			}
		}
		return pct(t.teto(), t.faixas[len(t.faixas)-1].aliquota)
	}
	total, piso := new(big.Rat), new(big.Rat)
	for _, f := range t.faixas {
		topo := f.ate
		if base.Cmp(topo) < 0 {
			topo = base
		}
		if topo.Cmp(piso) > 0 {
			total.Add(total, pct(menos(topo, piso), f.aliquota))
		}
		piso = f.ate
	}
	return total
}

func (t tabelaINSS) teto() *big.Rat { return t.faixas[len(t.faixas)-1].ate }

// imposto aplica a tabela com limites e parcela a deduzir multiplicados pelos meses (Lei 7.713 art. 12-A §1º).
func (t tabelaIRRF) imposto(base *big.Rat, meses int) *big.Rat {
	n := big.NewRat(int64(meses), 1)
	for _, f := range t.faixas {
		if f.ate == nil || base.Cmp(vezes(f.ate, n)) <= 0 {
			imposto := menos(pct(base, f.aliquota), vezes(f.deduzir, n))
			if imposto.Sign() < 0 {
				return new(big.Rat)
			}
			return imposto
		}
	}
	return new(big.Rat)
}

func rat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic("liquidacao: número inválido na tabela: " + s)
	}
	return r
}
