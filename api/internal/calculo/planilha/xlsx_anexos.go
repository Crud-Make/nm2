package planilha

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// abaCriterios: Critério, Escolha e Fonte (como no Word), mais se é o padrão; os fundamentos embaixo.
func abaCriterios(r motor.Resultado) aba {
	a := novaTabela("Critérios adotados", "Critérios adotados", "Critério", "Escolha", "Fonte", "Padrão")
	for _, cr := range r.Criterios {
		escolha := cr.Escolha
		if cr.PorForcaDoTitulo {
			escolha += " (por força do título)"
		}
		a.linha(texto(cr.Rotulo, papelNegrito), texto(escolha, papelNormal), texto(cr.Fonte, papelNormal), texto(simNao(cr.Padrao), papelNormal))
	}
	a.fimFiltro = len(a.linhas)
	if len(r.Fundamentos) > 0 {
		a.linha()
		a.linha(texto("Fundamentos", papelSecao))
		for _, f := range r.Fundamentos {
			a.nota("• " + f)
		}
	}
	a.medir()
	return a
}

// abaIndices: um mês por linha de cada série usada, com o valor nas casas gravadas.
func abaIndices(r motor.Resultado) aba {
	a := novaTabela("Índices", "Índices usados", "Série", "Código SGS", "Fonte", "Mês", "Valor")
	for _, ind := range r.Indices {
		for _, v := range ind.Valores {
			a.linha(texto(ind.Nome, papelNormal), texto(ind.Codigo, papelNormal), texto(ind.Fonte, papelNormal),
				celula{tipo: motor.ValorMes, valor: v.Mes}, celula{tipo: tipoNumero, valor: v.Valor})
		}
	}
	if len(r.Indices) == 0 {
		a.linha(texto("(nenhum índice usado)", papelNormal))
	}
	a.fimFiltro = len(a.linhas)
	a.medir()
	return a
}

// abaObservacoes: observações de quem calculou, ajustes do Caco, avisos do cálculo e o aviso fixo.
func abaObservacoes(c motor.Calculo) aba {
	a := aba{nome: "Observações", larguras: []float64{18, 18, 18, 40}}
	a.linha(texto("Observações", papelSecao))
	obs := "(sem observações)"
	if c.Observacoes != nil && strings.TrimSpace(*c.Observacoes) != "" {
		obs = *c.Observacoes
	}
	a.nota(obs)
	a.linha()
	a.linha(texto("Ajustes do Caco", papelSecao))
	a.linha(cabecalhos("Campo", "De", "Para", "Trecho")...)
	for _, aj := range c.AjustesDoCaco {
		a.linha(texto(aj.Campo, papelNormal), texto(textoDe(aj.De), papelNormal), texto(textoDe(aj.Para), papelNormal), texto(aj.Trecho, papelNormal))
	}
	if len(c.AjustesDoCaco) == 0 {
		a.linha(texto("(nenhum ajuste)", papelNormal), texto("", papelNormal), texto("", papelNormal), texto("", papelNormal))
	}
	a.linha()
	a.linha(texto("Avisos", papelSecao))
	vistos := map[string]bool{}
	for _, av := range append(c.Resultado.Avisos, avisos(c.Tipo)...) {
		if chave := strings.TrimSuffix(strings.TrimSpace(av), "."); !vistos[chave] {
			vistos[chave] = true
			a.nota(av)
		}
	}
	a.medir()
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
