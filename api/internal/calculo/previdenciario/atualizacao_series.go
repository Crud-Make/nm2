package previdenciario

import (
	"context"
	"fmt"
	"math/big"
	"slices"
	"sort"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Séries que o motor calcula e devolve junto, para a planilha mostrar de onde saiu cada taxa.
const (
	serieJurosPoupanca = "juros_poupanca"
	serieTaxaLegalINPC = "taxa_legal_inpc"
)

type descricaoSerieAt struct{ nome, codigo, fonte string }

const fonteSGS = "Banco Central do Brasil (SGS)"

var descricoesSeries = map[string]descricaoSerieAt{
	motor.SerieINPC:         {"INPC (IBGE), variação mensal %", "188", fonteSGS},
	motor.SerieIPCAE:        {"IPCA-E (IBGE), variação mensal %", "10764", fonteSGS},
	motor.SerieIPCA15:       {"IPCA-15 (IBGE), variação mensal %", "7478", fonteSGS},
	motor.SerieIPCA:         {"IPCA (IBGE), variação mensal %", "433", fonteSGS},
	motor.SerieSELIC:        {"SELIC acumulada no mês %", "4390", fonteSGS},
	motor.SerieMetaSELIC:    {"Meta SELIC no dia 1º, % a.a.", "432", fonteSGS},
	motor.SerieFatorSELICTL: {"Fator SELIC para a taxa legal", "29541", fonteSGS},
	motor.SerieTaxaLegal:    {"Taxa legal (Res. CMN 5.171/2024), % a.m.", "29543", fonteSGS},
	serieJurosPoupanca:      {"Juros da poupança aplicados no mês, % (0,5% ou 70% da meta SELIC mensalizada)", "", "calculado da meta SELIC (Manual CJF 4.3.2)"},
	serieTaxaLegalINPC:      {"Taxa legal com dedução do INPC, % a.m., aplicada no mês seguinte", "", "calculada da SGS 29541 e do INPC (Manual CJF 4.3.2, Nota 3)"},
}

// tabelaSeries guarda as séries. Na primeira passada (gravando) só anota os meses pedidos e devolve zero; o motor lê tudo de
// uma vez e, se faltar mês, junta todos os que faltam num só erro.
type tabelaSeries struct {
	gravando  bool
	pedidos   map[string]map[int]bool
	valores   map[string]map[int]*big.Rat
	derivadas map[string]map[int]*big.Rat
}

func novaTabelaSeries() *tabelaSeries {
	return &tabelaSeries{gravando: true, pedidos: map[string]map[int]bool{}, valores: map[string]map[int]*big.Rat{}, derivadas: map[string]map[int]*big.Rat{}}
}

func (t *tabelaSeries) v(serie string, m int) *big.Rat {
	if t.gravando {
		if t.pedidos[serie] == nil {
			t.pedidos[serie] = map[int]bool{}
		}
		t.pedidos[serie][m] = true
		return ratZero
	}
	return t.valores[serie][m]
}

// anotar guarda uma taxa calculada para devolver em Indices; o valor é o mesmo em toda parcela.
func (t *tabelaSeries) anotar(serie string, m int, v *big.Rat) {
	if t.gravando {
		return
	}
	if t.derivadas[serie] == nil {
		t.derivadas[serie] = map[int]*big.Rat{}
	}
	t.derivadas[serie][m] = v
}

func (t *tabelaSeries) carregar(ctx context.Context, l motor.Leitor) error {
	var faltando []motor.Faltando
	for _, serie := range chavesSeries(t.pedidos) {
		meses := mesesOrdenados(t.pedidos[serie])
		lidos, err := l.Serie(ctx, serie, mesTexto(meses[0]), mesTexto(meses[len(meses)-1]))
		if err != nil {
			return fmt.Errorf("ler série %s: %w", serie, err)
		}
		t.valores[serie] = map[int]*big.Rat{}
		var falta []string
		for _, m := range meses {
			v, ok := lidos[mesTexto(m)]
			if !ok || v == nil {
				falta = append(falta, mesTexto(m))
				continue
			}
			t.valores[serie][m] = v
		}
		if len(falta) > 0 {
			faltando = append(faltando, motor.Faltando{Serie: serie, Meses: falta})
		}
	}
	if len(faltando) > 0 {
		return &motor.ErroDeIndices{Faltando: faltando}
	}
	t.gravando = false
	return nil
}

func (t *tabelaSeries) indices() []motor.Indice {
	var out []motor.Indice
	for _, fonte := range []map[string]map[int]*big.Rat{t.valores, t.derivadas} {
		for _, serie := range chavesSeries(fonte) {
			d := descricoesSeries[serie]
			ind := motor.Indice{Serie: serie, Nome: d.nome, Codigo: d.codigo, Fonte: d.fonte}
			for _, m := range mesesOrdenados(fonte[serie]) {
				ind.Valores = append(ind.Valores, motor.ValorDoMes{Mes: mesTexto(m), Valor: textoExato(fonte[serie][m])})
			}
			out = append(out, ind)
		}
	}
	return out
}

func chavesSeries[V any](m map[string]V) []string {
	chaves := make([]string, 0, len(m))
	for k := range m {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	return chaves
}

func mesesOrdenados[V any](m map[int]V) []int {
	chaves := make([]int, 0, len(m))
	for k := range m {
		chaves = append(chaves, k)
	}
	slices.Sort(chaves)
	return chaves
}
