package planilha

import (
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// reDecimal é o número exato que o motor grava ("1234.56", "-0.5"); o resto é texto.
var reDecimal = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

// formatar escreve o valor do motor no formato brasileiro do tipo; o que não se lê como o tipo sai como veio.
func formatar(tipo, v string) string {
	switch tipo {
	case motor.ValorMoeda:
		if s, ok := decimalBR(v, 2, true); ok {
			if resto, neg := strings.CutPrefix(s, "-"); neg {
				return "-R$ " + resto
			}
			return "R$ " + s
		}
	case motor.ValorPercentual:
		if s, ok := decimalBR(v, max(casasDecimais(v), 2), true); ok {
			return s + "%"
		}
	case motor.ValorFator:
		if s, ok := decimalBR(v, casasDecimais(v), false); ok {
			return s
		}
	case motor.ValorInteiro, motor.ValorDias:
		if s, ok := decimalBR(v, 0, true); ok {
			return s
		}
	case motor.ValorData:
		if t, err := time.Parse(time.DateOnly, v); err == nil {
			return t.Format("02/01/2006")
		}
	case motor.ValorMes:
		if t, err := time.Parse("2006-01", v); err == nil {
			return t.Format("01/2006")
		}
	}
	return v
}

// decimalBR arredonda para casas e troca para vírgula decimal e ponto de milhar (com milhar).
func decimalBR(v string, casas int, milhar bool) (string, bool) {
	if !reDecimal.MatchString(v) {
		return v, false
	}
	r, _ := new(big.Rat).SetString(v)
	s := r.FloatString(casas)
	sinal := ""
	if r.Sign() < 0 && strings.Trim(s, "-0.") != "" {
		sinal = "-"
	}
	inteira, frac, _ := strings.Cut(strings.TrimPrefix(s, "-"), ".")
	if milhar {
		inteira = agrupar(inteira)
	}
	if frac != "" {
		inteira += "," + frac
	}
	return sinal + inteira, true
}

// agrupar põe o ponto de milhar nos dígitos.
func agrupar(d string) string {
	var b strings.Builder
	for i, c := range d {
		if i > 0 && (len(d)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return b.String()
}

// casasDecimais conta as casas depois do ponto do número do motor.
func casasDecimais(v string) int {
	if _, frac, ok := strings.Cut(v, "."); ok {
		return len(frac)
	}
	return 0
}
