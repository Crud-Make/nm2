package execucao

import (
	"fmt"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

func vazio(s string) *string {
	if s == "" {
		return nil
	}
	return motor.Texto(s)
}

// tabelaDatas: evento, fração, fundamento e data prevista (criminal.md §7, item 5).
func (c conta) tabelaDatas(chave, titulo string) motor.Tabela {
	t := motor.Tabela{Chave: chave, Titulo: titulo, Colunas: []motor.Coluna{
		{Chave: "evento", Rotulo: "Evento", Tipo: motor.ValorTexto},
		{Chave: "fracao", Rotulo: "Fração", Tipo: motor.ValorTexto},
		{Chave: "fundamento", Rotulo: "Fundamento", Tipo: motor.ValorTexto},
		{Chave: "data", Rotulo: "Data prevista", Tipo: motor.ValorData},
		{Chave: "observacao", Rotulo: "Observação", Tipo: motor.ValorTexto},
	}}
	for _, e := range c.eventos {
		d := ""
		if !e.data.IsZero() {
			d = formatar(e.data)
		}
		t.Linhas = append(t.Linhas, motor.Linha{Marca: motor.MarcaNormal, Valores: map[string]*string{
			"evento": motor.Texto(e.nome), "fracao": vazio(e.fracao), "fundamento": vazio(e.fundamento),
			"data": vazio(d), "observacao": vazio(e.obs)}})
	}
	return t
}

// tabelaCondenacoes: cada condenação com a versão da lei e o percentual aplicados (criminal.md §7, item 1).
func (c conta) tabelaCondenacoes() motor.Tabela {
	t := motor.Tabela{Chave: "condenacoes", Titulo: "Condenações", Colunas: []motor.Coluna{
		{Chave: "condenacao", Rotulo: "Nº", Tipo: motor.ValorInteiro},
		{Chave: "processo", Rotulo: "Processo", Tipo: motor.ValorTexto},
		{Chave: "crime", Rotulo: "Crime", Tipo: motor.ValorTexto},
		{Chave: "dataFato", Rotulo: "Data do fato", Tipo: motor.ValorData},
		{Chave: "pena", Rotulo: "Pena", Tipo: motor.ValorTexto},
		{Chave: "versao", Rotulo: "Lei aplicada", Tipo: motor.ValorTexto},
		{Chave: "percentual", Rotulo: "Progressão", Tipo: motor.ValorTexto},
		{Chave: "fundamento", Rotulo: "Fundamento", Tipo: motor.ValorTexto},
		{Chave: "testadas", Rotulo: "Versões testadas", Tipo: motor.ValorTexto},
		{Chave: "livramento", Rotulo: "Livramento", Tipo: motor.ValorTexto},
	}}
	for i, x := range c.p.condenacoes {
		e := c.escolhas[i]
		_, lc, _ := fracaoLivramento(x, e, c.p)
		t.Linhas = append(t.Linhas, motor.Linha{Marca: motor.MarcaNormal, Valores: map[string]*string{
			"condenacao": motor.Texto(itoa(i + 1)), "processo": vazio(x.processo), "crime": vazio(x.crime),
			"dataFato": motor.Texto(formatar(x.fato)),
			"pena":     motor.Texto(fmt.Sprintf("%da %dm %dd", x.anos, x.meses, x.dias)),
			"versao":   motor.Texto(e.versao.chave + " – " + e.versao.nome), "percentual": motor.Texto(e.regra.texto),
			"fundamento": motor.Texto(e.regra.inciso), "testadas": motor.Texto(strings.Join(e.testadas, "; ")),
			"livramento": motor.Texto(lc)}})
	}
	return t
}

// tabelaVersoes lista as linhas da tabela datada usadas no cálculo, com vigência e fonte (regra geral 2).
func tabelaVersoes(esc []escolha) motor.Tabela {
	t := motor.Tabela{Chave: "versoes", Titulo: "Tabela datada do art. 112 da LEP (versões usadas)", Colunas: []motor.Coluna{
		{Chave: "versao", Rotulo: "Versão", Tipo: motor.ValorTexto},
		{Chave: "de", Rotulo: "Fatos de", Tipo: motor.ValorData},
		{Chave: "ate", Rotulo: "Fatos até", Tipo: motor.ValorData},
		{Chave: "fonte", Rotulo: "Fonte", Tipo: motor.ValorTexto},
	}}
	for _, v := range versoes {
		usada := false
		for _, e := range esc {
			usada = usada || e.versao.chave == v.chave
		}
		if !usada {
			continue
		}
		de, ate := "", ""
		if !v.de.IsZero() {
			de = formatar(v.de)
		}
		if !v.ate.IsZero() {
			ate = formatar(v.ate)
		}
		t.Linhas = append(t.Linhas, motor.Linha{Marca: motor.MarcaNormal, Valores: map[string]*string{
			"versao": motor.Texto(v.chave + " – " + v.nome), "de": vazio(de), "ate": vazio(ate),
			"fonte": motor.Texto(v.fonte)}})
	}
	return t
}
