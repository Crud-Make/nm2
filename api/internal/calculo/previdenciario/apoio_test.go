package previdenciario

import (
	"context"
	"encoding/json"
	"math/big"
	"os"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// leitorDeTeste serve as séries baixadas do SGS (testdata) e o que o teste acrescentar.
type leitorDeTeste map[string]map[string]*big.Rat

func (l leitorDeTeste) Serie(_ context.Context, nome, de, ate string) (map[string]*big.Rat, error) {
	out := map[string]*big.Rat{}
	for m, v := range l[nome] {
		if m >= de && m <= ate {
			out[m] = v
		}
	}
	return out, nil
}

// novoLeitor carrega o INPC (SGS 188) e o salário mínimo (SGS 1619) de 2019 a 2026, baixados em 20/12/2026.
func novoLeitor(t *testing.T) leitorDeTeste {
	t.Helper()
	l := leitorDeTeste{}
	for nome, arq := range map[string]string{motor.SerieINPC: "testdata/inpc_sgs188.json",
		motor.SerieSalarioMinimo: "testdata/salario_minimo_sgs1619.json"} {
		b, err := os.ReadFile(arq)
		if err != nil {
			t.Fatal(err)
		}
		var linhas []struct{ Data, Valor string }
		if err := json.Unmarshal(b, &linhas); err != nil {
			t.Fatal(err)
		}
		l[nome] = map[string]*big.Rat{}
		for _, x := range linhas {
			l[nome][x.Data[6:]+"-"+x.Data[3:5]] = r(t, x.Valor)
		}
	}
	return l
}

func r(t *testing.T, s string) *big.Rat {
	t.Helper()
	v, ok := new(big.Rat).SetString(s)
	if !ok {
		t.Fatalf("número inválido %q", s)
	}
	return v
}

var hojeDeTeste = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)

// formularioBase é um formulário válido; mudar troca chaves (nil apaga).
func formularioBase(mudar map[string]any) json.RawMessage {
	f := map[string]any{
		"natureza": "previdenciario", "dib": "2025-03-10", "rmi": "2000.00", "dataFinal": "2026-06-30",
		"dataConta": "2026-11", "dataAjuizamento": "2026-01-15", "dataCitacao": "2026-02-10",
	}
	for k, v := range mudar {
		if v == nil {
			delete(f, k)
		} else {
			f[k] = v
		}
	}
	b, _ := json.Marshal(f)
	return b
}

func novoPedido(t *testing.T, mudar map[string]any) pedido {
	t.Helper()
	f, err := lerFormulario(formularioBase(mudar))
	if err != nil {
		t.Fatal(err)
	}
	p, err := validar(f, hojeDeTeste)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// rendasDe calcula a renda do pedido com as séries do leitor.
func rendasDe(t *testing.T, l leitorDeTeste, p pedido) ([]rendaDoMes, []string) {
	t.Helper()
	s, err := lerSeries(context.Background(), l, p)
	if err != nil {
		t.Fatal(err)
	}
	rendas, avisos := calcularRenda(p, s)
	if err := s.erro(); err != nil {
		t.Fatal(err)
	}
	return rendas, avisos
}

func rendaEm(t *testing.T, rendas []rendaDoMes, m string) rendaDoMes {
	t.Helper()
	for _, x := range rendas {
		if x.m.String() == m {
			return x
		}
	}
	t.Fatalf("sem renda em %s", m)
	return rendaDoMes{}
}
