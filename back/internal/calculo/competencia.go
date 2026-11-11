package calculo

import (
	"fmt"
	"math/big"
	"time"
)

// competencia é um mês contado desde o ano zero (ano*12 + mês-1): soma e compara como inteiro.
type competencia int

func competenciaDe(d time.Time) competencia { return competencia(d.Year()*12 + int(d.Month()) - 1) }

func (c competencia) ano() int { return int(c) / 12 }

func (c competencia) mesDoAno() time.Month { return time.Month(int(c)%12 + 1) }

func (c competencia) primeiroDia() time.Time {
	return time.Date(c.ano(), c.mesDoAno(), 1, 0, 0, 0, 0, time.UTC)
}

// String é a chave AAAA-MM do índice e da parcela.
func (c competencia) String() string { return fmt.Sprintf("%04d-%02d", c.ano(), c.mesDoAno()) }

// centavos arredonda ao centavo, meio para cima (spec 035, item 7), em conta exata: piso((2·num + den) / (2·den)).
// Os valores da planilha nunca são negativos.
func centavos(x *big.Rat) int64 {
	num := new(big.Int).Lsh(x.Num(), 1)
	num.Add(num, x.Denom())
	return num.Quo(num, new(big.Int).Lsh(x.Denom(), 1)).Int64()
}

// rat é o inteiro como racional exato.
func rat(n int64) *big.Rat { return new(big.Rat).SetInt64(n) }

// produto devolve a·b sem mexer nos dois.
func produto(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }

// umMais é 1 + v/100, o fator de um mês de índice em porcentagem.
func umMais(v *big.Rat) *big.Rat {
	f := new(big.Rat).Quo(v, rat(100))
	return f.Add(f, rat(1))
}
