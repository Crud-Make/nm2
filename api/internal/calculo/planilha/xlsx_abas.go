package planilha

import (
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// tipoNumero é o número sem formato próprio (valor de índice): casas do motor, sem símbolo.
const tipoNumero = "numero"

// celula é uma célula da planilha: o valor exato do motor, o tipo que diz como gravá-lo e o papel que diz o visual.
type celula struct {
	tipo, valor string
	papel       papel
}

// aba é uma folha do .xlsx. Na aba de tabela a linha 1 é o título, a 2 o cabeçalho (congelado com a 1ª coluna)
// e fimFiltro a última linha do autofiltro; mesclas são as linhas de nota que ocupam a largura toda.
type aba struct {
	nome      string
	linhas    [][]celula
	tabela    bool
	fimFiltro int
	mesclas   []int
	larguras  []float64
	alturas   map[int]float64
}

func texto(v string, p papel) celula { return celula{tipo: motor.ValorTexto, valor: v, papel: p} }

func cabecalhos(rotulos ...string) []celula {
	l := make([]celula, len(rotulos))
	for i, r := range rotulos {
		l[i] = texto(r, papelCabecalho)
	}
	return l
}

func (a *aba) linha(c ...celula) { a.linhas = append(a.linhas, c) }

func (a *aba) nota(v string) {
	a.mesclas = append(a.mesclas, len(a.linhas))
	a.linha(texto(v, papelNota))
}

// novaTabela abre a aba com o título na linha 1 e o cabeçalho na 2.
func novaTabela(nome, titulo string, rotulos ...string) aba {
	a := aba{nome: nome, tabela: true}
	a.linha(texto(titulo, papelSecao))
	a.linha(cabecalhos(rotulos...)...)
	return a
}

// abaResumo: título, identificação do processo, o resumo com o total destacado e os avisos.
func abaResumo(c motor.Calculo) aba {
	a := aba{nome: "Resumo"}
	a.linha(texto("Memória de cálculo", papelTitulo))
	a.linha(texto(c.Resultado.Titulo, papelSecao))
	a.linha()
	a.linha(cabecalhos("Identificação", "")...)
	for _, it := range cabecalho(c) {
		a.linha(texto(it.Rotulo, papelNegrito), celula{tipo: it.Tipo, valor: it.Valor, papel: papelValor})
	}
	a.linha()
	a.linha(cabecalhos("Resumo", "Valor")...)
	for _, it := range c.Resultado.Resumo {
		p, rotulo := papelNormal, papelNegrito
		if it.Destaque {
			p, rotulo = papelTotal, papelTotal
		}
		a.linha(texto(it.Rotulo, rotulo), celula{tipo: it.Tipo, valor: it.Valor, papel: p})
	}
	a.linha()
	for _, av := range avisos(c.Tipo) {
		a.nota(av)
	}
	a.medir()
	return a
}

// abaTabela: uma linha por linha do motor, a prescrita em cinza, e a linha de Total com o total gravado (sem fórmula).
func abaTabela(nome string, t motor.Tabela) aba {
	rotulos := make([]string, len(t.Colunas))
	for i, col := range t.Colunas {
		rotulos[i] = col.Rotulo
	}
	a := novaTabela(nome, t.Titulo, rotulos...)
	for _, l := range t.Linhas {
		p := papelNormal
		switch l.Marca {
		case motor.MarcaPrescrita:
			p = papelPrescrita
		case motor.MarcaSubtotal:
			p = papelNegrito
		case motor.MarcaTotal:
			p = papelTotal
		}
		linha := make([]celula, len(t.Colunas))
		for i, col := range t.Colunas {
			linha[i] = celula{tipo: col.Tipo, valor: valor(l, col.Chave), papel: p}
		}
		a.linha(linha...)
	}
	a.fimFiltro = len(a.linhas)
	if temTotal(t) {
		a.linha(linhaTotal(t)...)
	}
	a.medir()
	return a
}

func linhaTotal(t motor.Tabela) []celula {
	linha := make([]celula, len(t.Colunas))
	rotulo := false
	for i, col := range t.Colunas {
		switch {
		case col.Somar:
			linha[i] = celula{tipo: col.Tipo, valor: total(t, col.Chave), papel: papelTotal}
		case !rotulo:
			linha[i], rotulo = texto("Total", papelTotal), true
		default:
			linha[i] = texto("", papelTotal)
		}
	}
	return linha
}
