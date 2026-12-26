package jornada

import (
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

func data(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func r(s string) *big.Rat {
	x, ok := new(big.Rat).SetString(s)
	if !ok {
		panic(s)
	}
	return x
}

// contrato de 2.200 por mês (hora de R$ 10 no divisor 220), pedido de demissão, sem aviso indenizado.
func contrato(admissao, dispensa string) verba.Contrato {
	return verba.Contrato{Admissao: data(admissao), Dispensa: data(dispensa), Modalidade: "pedido_demissao",
		Aviso: "trabalhado", Salarios: map[string]*big.Rat{admissao[:7]: r("2200")}, JornadaSemanal: 44, Categoria: "comum"}
}

func calcular(t *testing.T, c verba.Contrato, e Entrada) []verba.Parcela {
	t.Helper()
	ps, cs, err := Calcular(c, e)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) == 0 {
		t.Fatal("sem critérios")
	}
	return ps
}

// valorDe soma as parcelas da rubrica na competência ("" = todas).
func valorDe(ps []verba.Parcela, rubrica, comp string) string {
	t := new(big.Rat)
	for _, x := range ps {
		if x.Rubrica == rubrica && (comp == "" || x.Competencia == comp) {
			t.Add(t, x.Valor)
		}
	}
	return t.FloatString(2)
}

func achar(t *testing.T, ps []verba.Parcela, rubrica, comp string) verba.Parcela {
	t.Helper()
	for _, x := range ps {
		if x.Rubrica == rubrica && x.Competencia == comp {
			return x
		}
	}
	t.Fatalf("sem %s em %s", rubrica, comp)
	return verba.Parcela{}
}

func erroDeCampo(t *testing.T, err error, chave string) {
	t.Helper()
	var ec *motor.ErroDeCampo
	if !errors.As(err, &ec) || ec.Campo != chave {
		t.Fatalf("erro = %v, quer ErroDeCampo em %s", err, chave)
	}
}

func um(c string, he50, he100, not, heNot string) HorasDoMes {
	h := HorasDoMes{Competencia: c}
	for _, x := range []struct {
		s   string
		dst **big.Rat
	}{{he50, &h.HE50}, {he100, &h.HE100}, {not, &h.HorasNoturnas}, {heNot, &h.HENoturnas}} {
		if x.s != "" {
			*x.dst = r(x.s)
		}
	}
	return h
}
