package planilha

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Fonte da célula: escolhe o grupo de estilos em estilosXML.
const (
	fonteNormal = iota
	fonteNegrito
	fontePrescrita
	fonteCabecalho
)

// tipoNumero é o número sem formato próprio (valor de índice): Geral no Excel.
const tipoNumero = "numero"

// celula é uma célula da planilha: o valor exato do motor, o tipo que diz como gravá-lo e, no total, a fórmula.
type celula struct {
	tipo, valor, formula string
	fonte                int
}

// aba é uma folha do .xlsx; congelar fixa a primeira linha (cabeçalho).
type aba struct {
	nome     string
	larguras []float64
	linhas   [][]celula
	congelar bool
}

func texto(v string, fonte int) celula { return celula{tipo: motor.ValorTexto, valor: v, fonte: fonte} }

func cabecalhos(rotulos ...string) []celula {
	l := make([]celula, len(rotulos))
	for i, r := range rotulos {
		l[i] = texto(r, fonteCabecalho)
	}
	return l
}

func abaResumo(c motor.Calculo) aba {
	a := aba{nome: "Resumo", larguras: []float64{30, 40}}
	a.linhas = append(a.linhas, []celula{texto(c.Resultado.Titulo, fonteNegrito)}, nil)
	for _, it := range cabecalho(c) {
		a.linhas = append(a.linhas, []celula{texto(it.Rotulo, fonteNegrito), {tipo: it.Tipo, valor: it.Valor}})
	}
	a.linhas = append(a.linhas, nil, cabecalhos("Item", "Valor"))
	for _, it := range c.Resultado.Resumo {
		f := fonteNormal
		if it.Destaque {
			f = fonteNegrito
		}
		a.linhas = append(a.linhas, []celula{texto(it.Rotulo, f), {tipo: it.Tipo, valor: it.Valor, fonte: f}})
	}
	a.linhas = append(a.linhas, nil)
	for _, av := range avisos(c.Tipo) {
		a.linhas = append(a.linhas, []celula{texto(av, fonteNegrito)})
	}
	return a
}

// abaTabela põe o cabeçalho na linha 1, uma linha por linha do motor e, se alguma coluna soma, a linha de TOTAL.
func abaTabela(nome string, t motor.Tabela) aba {
	a := aba{nome: nome, congelar: true}
	rotulos := make([]string, len(t.Colunas))
	for i, col := range t.Colunas {
		rotulos[i] = col.Rotulo
		a.larguras = append(a.larguras, largura(col))
	}
	a.linhas = append(a.linhas, cabecalhos(rotulos...))
	for _, l := range t.Linhas {
		f := fonteNormal
		switch l.Marca {
		case motor.MarcaPrescrita:
			f = fontePrescrita
		case motor.MarcaSubtotal, motor.MarcaTotal:
			f = fonteNegrito
		}
		linha := make([]celula, len(t.Colunas))
		for i, col := range t.Colunas {
			linha[i] = celula{tipo: col.Tipo, valor: valor(l, col.Chave), fonte: f}
		}
		a.linhas = append(a.linhas, linha)
	}
	if temTotal(t) {
		a.linhas = append(a.linhas, linhaTotal(t))
	}
	return a
}

// linhaTotal soma, por fórmula, só as linhas que entram no total; o valor em cache é o total do motor.
func linhaTotal(t motor.Tabela) []celula {
	faixas := faixasDoTotal(t.Linhas)
	linha := make([]celula, len(t.Colunas))
	rotulo := false
	for i, col := range t.Colunas {
		switch {
		case col.Somar:
			partes := make([]string, len(faixas))
			for j, f := range faixas {
				partes[j] = fmt.Sprintf("%s%d:%s%d", letra(i), f[0], letra(i), f[1])
			}
			formula := "SUM(" + strings.Join(partes, ",") + ")"
			if len(faixas) == 0 {
				formula = "0"
			}
			linha[i] = celula{tipo: col.Tipo, valor: total(t, col.Chave), formula: formula, fonte: fonteNegrito}
		case !rotulo:
			linha[i], rotulo = texto("TOTAL", fonteNegrito), true
		default:
			linha[i] = texto("", fonteNegrito)
		}
	}
	return linha
}

// faixasDoTotal são as linhas do Excel (a partir da 2) seguidas que entram no total.
func faixasDoTotal(linhas []motor.Linha) [][2]int {
	var faixas [][2]int
	for i, l := range linhas {
		n := i + 2
		if !somaLinha(l) {
			continue
		}
		if k := len(faixas) - 1; k >= 0 && faixas[k][1] == n-1 {
			faixas[k][1] = n
			continue
		}
		faixas = append(faixas, [2]int{n, n})
	}
	return faixas
}

func largura(col motor.Coluna) float64 {
	padrao := map[string]float64{motor.ValorMoeda: 16, motor.ValorPercentual: 11, motor.ValorFator: 13, motor.ValorData: 12, motor.ValorMes: 10}[col.Tipo]
	if padrao == 0 {
		padrao = 14
	}
	return min(max(float64(len([]rune(col.Rotulo)))+2, padrao), 50)
}

func abaIndices(r motor.Resultado) aba {
	a := aba{nome: "Índices", congelar: true, larguras: []float64{28, 12, 40, 10, 14}}
	a.linhas = append(a.linhas, cabecalhos("Série", "Código SGS", "Fonte", "Mês", "Valor"))
	for _, ind := range r.Indices {
		for _, v := range ind.Valores {
			a.linhas = append(a.linhas, []celula{texto(ind.Nome, 0), texto(ind.Codigo, 0), texto(ind.Fonte, 0),
				{tipo: motor.ValorMes, valor: v.Mes}, {tipo: tipoNumero, valor: v.Valor}})
		}
	}
	return a
}

func abaCriterios(r motor.Resultado) aba {
	a := aba{nome: "Critérios adotados", congelar: true, larguras: []float64{30, 40, 50, 9, 18}}
	a.linhas = append(a.linhas, cabecalhos("Critério", "Escolha", "Fonte", "Padrão", "Por força do título"))
	for _, cr := range r.Criterios {
		a.linhas = append(a.linhas, []celula{texto(cr.Rotulo, 0), texto(cr.Escolha, 0), texto(cr.Fonte, 0),
			texto(simNao(cr.Padrao), 0), texto(simNao(cr.PorForcaDoTitulo), 0)})
	}
	if len(r.Fundamentos) > 0 {
		a.linhas = append(a.linhas, nil, []celula{texto("Fundamentos", fonteNegrito)})
		for _, f := range r.Fundamentos {
			a.linhas = append(a.linhas, []celula{texto(f, 0)})
		}
	}
	return a
}

func abaObservacoes(c motor.Calculo) aba {
	a := aba{nome: "Observações", larguras: []float64{24, 24, 24, 60}}
	obs := "(sem observações)"
	if c.Observacoes != nil && strings.TrimSpace(*c.Observacoes) != "" {
		obs = *c.Observacoes
	}
	a.linhas = append(a.linhas, []celula{texto("Observações", fonteNegrito)}, []celula{texto(obs, 0)}, nil)
	a.linhas = append(a.linhas, []celula{texto("Ajustes do Caco", fonteNegrito)}, cabecalhos("Campo", "De", "Para", "Trecho"))
	for _, aj := range c.AjustesDoCaco {
		a.linhas = append(a.linhas, []celula{texto(aj.Campo, 0), texto(textoDe(aj.De), 0), texto(textoDe(aj.Para), 0), texto(aj.Trecho, 0)})
	}
	if len(c.Resultado.Avisos) > 0 {
		a.linhas = append(a.linhas, nil, []celula{texto("Avisos do cálculo", fonteNegrito)})
		for _, av := range c.Resultado.Avisos {
			a.linhas = append(a.linhas, []celula{texto(av, 0)})
		}
	}
	a.linhas = append(a.linhas, nil)
	for _, av := range avisos(c.Tipo) {
		a.linhas = append(a.linhas, []celula{texto(av, fonteNegrito)})
	}
	return a
}

func simNao(b bool) string {
	if b {
		return "Sim"
	}
	return "Não"
}

// textoDe escreve o de/para de um ajuste, que pode vir como texto, número ou lista.
func textoDe(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		return simNao(x)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

// letra é a coluna do Excel (0 → A, 26 → AA).
func letra(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

// ref é a referência da célula (coluna i, linha n a partir de 1).
func ref(i, n int) string { return letra(i) + strconv.Itoa(n) }
