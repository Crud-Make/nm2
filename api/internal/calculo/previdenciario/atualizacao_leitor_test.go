package previdenciario

import (
	"context"
	"encoding/json"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Arquivos de testdata baixados do SGS do Banco Central (api.bcb.gov.br) em 20/12/2026; a 432 é diária e o arquivo
// guarda o dia 1º de cada mês e os dias de reunião do Copom.
var arquivoDaSerieAt = map[string]string{
	motor.SerieINPC:         "sgs_188.json",
	motor.SerieSELIC:        "sgs_4390.json",
	motor.SerieIPCAE:        "sgs_10764.json",
	motor.SerieIPCA15:       "sgs_7478.json",
	motor.SerieIPCA:         "sgs_433.json",
	motor.SerieFatorSELICTL: "sgs_29541.json",
	motor.SerieTaxaLegal:    "sgs_29543.json",
	motor.SerieMetaSELIC:    "sgs_432.json",
}

// leitorAtualizacao lê as séries de testdata; tirar apaga meses para provocar a falta de índice.
type leitorAtualizacao struct {
	series map[string]map[string]*big.Rat
}

func novoLeitorAtualizacao(t *testing.T) *leitorAtualizacao {
	t.Helper()
	l := &leitorAtualizacao{series: map[string]map[string]*big.Rat{}}
	for serie, arq := range arquivoDaSerieAt {
		b, err := os.ReadFile(filepath.Join("testdata", arq))
		if err != nil {
			t.Fatalf("ler %s: %v", arq, err)
		}
		var pontos []struct{ Data, Valor string }
		if err := json.Unmarshal(b, &pontos); err != nil {
			t.Fatalf("decodificar %s: %v", arq, err)
		}
		l.series[serie] = map[string]*big.Rat{}
		for _, p := range pontos {
			partes := strings.Split(p.Data, "/") // dd/mm/aaaa
			if partes[0] != "01" {
				continue // série diária reduzida ao dia 1º do mês
			}
			v, ok := new(big.Rat).SetString(p.Valor)
			if !ok {
				t.Fatalf("%s: valor %q", arq, p.Valor)
			}
			l.series[serie][partes[2]+"-"+partes[1]] = v
		}
	}
	return l
}

func (l *leitorAtualizacao) tirar(serie string, meses ...string) {
	for _, m := range meses {
		delete(l.series[serie], m)
	}
}

func (l *leitorAtualizacao) Serie(_ context.Context, nome, de, ate string) (map[string]*big.Rat, error) {
	out := map[string]*big.Rat{}
	for m, v := range l.series[nome] {
		if m >= de && m <= ate {
			out[m] = v
		}
	}
	return out, nil
}

func ratTeste(t *testing.T, s string) *big.Rat {
	t.Helper()
	v, ok := new(big.Rat).SetString(s)
	if !ok {
		t.Fatalf("número %q", s)
	}
	return v
}

func conferirRat(t *testing.T, rotulo string, obtido *big.Rat, esperado string) {
	t.Helper()
	if obtido == nil || obtido.Cmp(ratTeste(t, esperado)) != 0 {
		got := "<nil>"
		if obtido != nil {
			got = obtido.FloatString(10)
		}
		t.Errorf("%s = %s, esperado %s", rotulo, got, esperado)
	}
}

func somaTotais(ps []ParcelaAtualizada) *big.Rat {
	total := new(big.Rat)
	for _, p := range ps {
		total.Add(total, p.Total)
	}
	return total
}

func parcelasDeMil(competencias ...string) []Parcela {
	ps := make([]Parcela, len(competencias))
	for i, c := range competencias {
		ps[i] = Parcela{Competencia: c, Valor: big.NewRat(1000, 1)}
	}
	return ps
}

func valoresDoIndice(ind []motor.Indice, serie string) map[string]string {
	out := map[string]string{}
	for _, i := range ind {
		if i.Serie == serie {
			for _, v := range i.Valores {
				out[v.Mes] = v.Valor
			}
		}
	}
	return out
}
