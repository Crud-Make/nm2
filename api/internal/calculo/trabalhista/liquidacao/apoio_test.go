package liquidacao

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// leitorFalso devolve, de cada série, os meses pedidos que existirem no mapa.
type leitorFalso map[string]map[string]string

func (f leitorFalso) Serie(_ context.Context, nome, de, ate string) (map[string]*big.Rat, error) {
	out := map[string]*big.Rat{}
	for m, v := range f[nome] {
		if m >= de && m <= ate {
			out[m] = rat(v)
		}
	}
	return out, nil
}

// todos põe o mesmo valor na série em cada mês de de a ate.
func todos(v string, de, ate string) map[string]string {
	out := map[string]string{}
	for m := mesDe(dia(de + "-01")); m <= mesDe(dia(ate+"-01")); m++ {
		out[m.String()] = v
	}
	return out
}

func dia(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

func contrato(ajuizamento, calculo string) verba.Contrato {
	return verba.Contrato{Admissao: dia("2015-01-01"), Dispensa: dia(ajuizamento).AddDate(0, -1, 0), Ajuizamento: dia(ajuizamento),
		DataCalculo: dia(calculo), Aviso: "trabalhado"}
}

func parcela(rubrica, competencia, vencimento, valor string) verba.Parcela {
	return verba.Parcela{Rubrica: rubrica, Competencia: competencia, Vencimento: dia(vencimento), Valor: rat(valor)}
}

// padroes são as opções que o formulário manda por padrão.
func padroes() Opcoes {
	return Opcoes{PrescricaoQuinquenal: true, DeduzirINSS: true}
}

func liquidar(t *testing.T, l leitorFalso, c verba.Contrato, ps []verba.Parcela, o Opcoes) Resultado {
	t.Helper()
	r, err := Liquidar(context.Background(), l, c, ps, o)
	if err != nil {
		t.Fatalf("Liquidar: %v", err)
	}
	return r
}

func igual(t *testing.T, oque string, got *big.Rat, want string) {
	t.Helper()
	if got == nil || got.Cmp(rat(want)) != 0 {
		t.Errorf("%s = %v, quero %s", oque, texto(got), want)
	}
}

func texto(r *big.Rat) string {
	if r == nil {
		return "nil"
	}
	return r.FloatString(4)
}
