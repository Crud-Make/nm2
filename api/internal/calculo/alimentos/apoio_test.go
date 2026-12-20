package alimentos

import (
	"context"
	"encoding/json"
	"math/big"
	"os"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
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

// novoLeitor carrega salário mínimo (1619), SELIC (4390), IPCA (433), taxa legal (29543) e INPC (188), de 20/12/2026.
func novoLeitor(t *testing.T) leitorDeTeste {
	t.Helper()
	l := leitorDeTeste{}
	for nome, arq := range map[string]string{motor.SerieSalarioMinimo: "testdata/salario_minimo_sgs1619.json",
		motor.SerieSELIC: "testdata/selic_sgs4390.json", motor.SerieIPCA: "testdata/ipca_sgs433.json",
		motor.SerieTaxaLegal: "testdata/taxa_legal_sgs29543.json", motor.SerieINPC: "testdata/inpc_sgs188.json"} {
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

func dia(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

var hojeDeTeste = time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)

// formularioBase: 30% do salário mínimo, dia 10, de jan./2024 a 30/11/2026; mudar troca chaves (nil apaga).
func formularioBase(mudar map[string]any) json.RawMessage {
	f := map[string]any{"tituloData": "2023-12-01", "modalidade": percentualSM, "percentual": "30",
		"diaVencimento": 10, "inicio": "2024-01-01", "fim": "2026-11-30", "dataAjuizamento": "2026-11-20"}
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

// prestacoesDe gera o cronograma do pedido com o salário mínimo do leitor.
func prestacoesDe(t *testing.T, l leitorDeTeste, p pedido) []*prestacao {
	t.Helper()
	vs := vencimentos(p)
	sm, err := lerSalarioMinimo(context.Background(), l, vs)
	if err != nil {
		t.Fatal(err)
	}
	ps, err := cronograma(p, vs, sm)
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

// atualizadorFalso: sem correção, juros simples de 0,1% ao dia corrido, sem arredondar; recusa data antes do início.
func atualizadorFalso(t *testing.T) atualizador {
	return func(s civel.Saldo, ate time.Time) (civel.Atualizado, error) {
		if ate.Before(s.InicioJuros) {
			t.Fatalf("atualizou %s antes do início (%s)", s.Descricao, formatar(ate))
		}
		dias := int64(ate.Sub(s.InicioJuros).Hours() / 24)
		juros := new(big.Rat).Mul(s.Valor, big.NewRat(dias, 1000))
		return civel.Atualizado{Saldo: s, Ate: ate, Fator: rat(1), Corrigido: new(big.Rat).Set(s.Valor),
			JurosPercentual: big.NewRat(dias, 10), Juros: juros, Total: soma(s.Valor, juros)}, nil
	}
}

func conferir(t *testing.T, nome string, got *big.Rat, want string) {
	t.Helper()
	if got.Cmp(r(t, want)) != 0 {
		t.Errorf("%s = %s, quer %s", nome, got.FloatString(6), want)
	}
}
