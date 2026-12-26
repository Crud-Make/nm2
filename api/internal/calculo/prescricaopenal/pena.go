package prescricaopenal

import (
	"fmt"
	"math/big"
	"strings"
	"time"
)

// penaAMD é a pena como a sentença escreve: anos, meses e dias.
type penaAMD struct{ anos, meses, dias int }

func (p penaAMD) vazia() bool { return p.anos == 0 && p.meses == 0 && p.dias == 0 }

// emMeses converte para meses exatos; o dia vale 1/30 de mês só para achar a faixa do art. 109.
func (p penaAMD) emMeses() *big.Rat {
	r := big.NewRat(int64(p.dias), 30)
	return r.Add(r, big.NewRat(int64(p.anos*12+p.meses), 1))
}

// textoPena escreve meses exatos como "1a 2m 10d", desprezada a fração de dia (CP art. 11).
func textoPena(r *big.Rat) string {
	meses := new(big.Int).Quo(r.Num(), r.Denom())
	resto := new(big.Rat).Sub(r, new(big.Rat).SetInt(meses))
	resto.Mul(resto, big.NewRat(30, 1))
	dias := new(big.Int).Quo(resto.Num(), resto.Denom())
	m := meses.Int64()
	var partes []string
	if m/12 > 0 {
		partes = append(partes, fmt.Sprintf("%da", m/12))
	}
	if m%12 > 0 {
		partes = append(partes, fmt.Sprintf("%dm", m%12))
	}
	if dias.Sign() > 0 || len(partes) == 0 {
		partes = append(partes, dias.String()+"d")
	}
	return strings.Join(partes, " ")
}

// textoPrazo escreve um prazo em meses inteiros: "5 anos e 4 meses".
func textoPrazo(meses int) string {
	plural := func(n int, um, varios string) string {
		if n == 1 {
			return "1 " + um
		}
		return fmt.Sprintf("%d %s", n, varios)
	}
	switch a, m := meses/12, meses%12; {
	case m == 0:
		return plural(a, "ano", "anos")
	case a == 0:
		return plural(m, "mês", "meses")
	default:
		return plural(a, "ano", "anos") + " e " + plural(m, "mês", "meses")
	}
}

// linha109 é uma linha datada da tabela do CP art. 109: faixa da pena, prazo e lei que a deu.
type linha109 struct {
	inciso     string
	faixa      string
	prazoMeses int
	de, ate    time.Time // vigência pela data do fato; zero = sem limite
	fonte      string
}

// vigencia12234 é o início da Lei 12.234/2010 (publicada no DOU de 06/05/2010, vigência na publicação).
var vigencia12234 = time.Date(2010, 5, 6, 0, 0, 0, 0, time.UTC)

var tabela109 = []linha109{
	{inciso: "I", faixa: "superior a 12 anos", prazoMeses: 240, fonte: fonte109 + ", I (Lei 7.209/1984)"},
	{inciso: "II", faixa: "superior a 8 até 12 anos", prazoMeses: 192, fonte: fonte109 + ", II (Lei 7.209/1984)"},
	{inciso: "III", faixa: "superior a 4 até 8 anos", prazoMeses: 144, fonte: fonte109 + ", III (Lei 7.209/1984)"},
	{inciso: "IV", faixa: "superior a 2 até 4 anos", prazoMeses: 96, fonte: fonte109 + ", IV (Lei 7.209/1984)"},
	{inciso: "V", faixa: "de 1 até 2 anos", prazoMeses: 48, fonte: fonte109 + ", V (Lei 7.209/1984)"},
	{inciso: "VI", faixa: "inferior a 1 ano", prazoMeses: 24, ate: vigencia12234.AddDate(0, 0, -1),
		fonte: fonte109 + ", VI (Lei 7.209/1984)"},
	{inciso: "VI", faixa: "inferior a 1 ano", prazoMeses: 36, de: vigencia12234, fonte: fonte109 + ", VI (Lei 12.234/2010)"},
}

// incisoDe acha o inciso do art. 109 pela pena em meses.
func incisoDe(meses *big.Rat) string {
	acima := func(n int64) bool { return meses.Cmp(big.NewRat(n, 1)) > 0 }
	switch {
	case acima(144):
		return "I"
	case acima(96):
		return "II"
	case acima(48):
		return "III"
	case acima(24):
		return "IV"
	case meses.Cmp(big.NewRat(12, 1)) >= 0:
		return "V"
	}
	return "VI"
}

// linhaDoPrazo escolhe a linha do art. 109 pela faixa da pena e pela data do fato (lei mais grave não retroage).
func linhaDoPrazo(meses *big.Rat, fato time.Time) linha109 {
	inciso := incisoDe(meses)
	for _, l := range tabela109 {
		if l.inciso == inciso && (l.de.IsZero() || !fato.Before(l.de)) && (l.ate.IsZero() || !fato.After(l.ate)) {
			return l
		}
	}
	return tabela109[0]
}
