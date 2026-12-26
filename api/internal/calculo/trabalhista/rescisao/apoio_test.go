package rescisao

import (
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// data lê "dd/mm/aaaa".
func data(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse("02/01/2006", s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// reais lê "1234.56".
func reais(t *testing.T, s string) *big.Rat {
	t.Helper()
	v, ok := new(big.Rat).SetString(s)
	if !ok {
		t.Fatalf("valor inválido %q", s)
	}
	return v
}

// contrato é o do exemplo de trabalhista.md §10, com a modalidade e o aviso trocáveis.
func contrato(t *testing.T, modalidade, aviso string) verba.Contrato {
	return verba.Contrato{Admissao: data(t, "02/05/2022"), Dispensa: data(t, "15/03/2025"),
		Ajuizamento: data(t, "10/06/2025"), Modalidade: modalidade, Aviso: aviso,
		Salarios: map[string]*big.Rat{"2022-05": reais(t, "3000")}, JornadaSemanal: 44, Categoria: "comum"}
}

// exemplo é a entrada do §10: 2022/23 gozadas e pagas, rescisórias pagas no prazo, depósitos de R$ 8.000.
func exemplo(t *testing.T) Entrada {
	return Entrada{Ferias: []PeriodoDeFerias{{Inicio: data(t, "02/05/2022"), Gozadas: true, Pagas: true}},
		FGTSDepositado: reais(t, "8000"), DataPagamentoRescisorias: data(t, "20/03/2025"), Multa467Inclui40: true}
}

// calcular roda e falha o teste se der erro.
func calcular(t *testing.T, c verba.Contrato, e Entrada) []verba.Parcela {
	t.Helper()
	ps, _, err := Calcular(c, e)
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

// porRubrica soma o líquido de cada rubrica, em texto com 2 casas.
func porRubrica(ps []verba.Parcela) map[string]string {
	somas := map[string]*big.Rat{}
	for _, p := range ps {
		if somas[p.Rubrica] == nil {
			somas[p.Rubrica] = new(big.Rat)
		}
		somas[p.Rubrica].Add(somas[p.Rubrica], p.Valor)
	}
	out := map[string]string{}
	for r, v := range somas {
		out[r] = v.FloatString(2)
	}
	return out
}

// conferir compara as rubricas esperadas; "" espera a rubrica ausente.
func conferir(t *testing.T, ps []verba.Parcela, quer map[string]string) {
	t.Helper()
	tem := porRubrica(ps)
	for r, v := range quer {
		if tem[r] != v {
			t.Errorf("%s = %q, quer %q", r, tem[r], v)
		}
	}
}

// campoDoErro devolve o campo do ErroDeCampo, ou "" se o erro é outro.
func campoDoErro(err error) string {
	var ec *motor.ErroDeCampo
	if errors.As(err, &ec) {
		return ec.Campo
	}
	return ""
}
