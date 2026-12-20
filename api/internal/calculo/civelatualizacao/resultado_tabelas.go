package civelatualizacao

import (
	"math/big"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// colunasParcelas seguem civel-e-alimentos.md §A.6; só pagamentos e saldo somam, porque o saldo de uma linha
// abatida segue na linha seguinte.
var colunasParcelas = []motor.Coluna{
	{Chave: "parcela", Rotulo: "Parcela", Tipo: motor.ValorInteiro},
	{Chave: "descricao", Rotulo: "Descrição", Tipo: motor.ValorTexto},
	{Chave: "valorOriginal", Rotulo: "Valor original", Tipo: motor.ValorMoeda},
	{Chave: "inicioCorrecao", Rotulo: "Data-base correção", Tipo: motor.ValorData},
	{Chave: "indices", Rotulo: "Índice(s)", Tipo: motor.ValorTexto},
	{Chave: "fator", Rotulo: "Fator acumulado", Tipo: motor.ValorFator},
	{Chave: "corrigido", Rotulo: "Valor corrigido", Tipo: motor.ValorMoeda},
	{Chave: "inicioJuros", Rotulo: "Início juros", Tipo: motor.ValorData},
	{Chave: "taxas", Rotulo: "Taxa(s)", Tipo: motor.ValorTexto},
	{Chave: "jurosPercentual", Rotulo: "Juros % acumulado", Tipo: motor.ValorPercentual},
	{Chave: "juros", Rotulo: "Juros R$", Tipo: motor.ValorMoeda},
	{Chave: "corrigidoMaisJuros", Rotulo: "Corrigido + juros", Tipo: motor.ValorMoeda},
	{Chave: "ate", Rotulo: "Atualizado até", Tipo: motor.ValorData},
	{Chave: "abatido", Rotulo: "Pagamentos abatidos", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "saldo", Rotulo: "Saldo", Tipo: motor.ValorMoeda, Somar: true},
}

// tabelaParcelas: uma linha por saldo atualizado, na ordem das parcelas e das datas.
func (pl planilha) tabelaParcelas() motor.Tabela {
	t := motor.Tabela{Chave: "parcelas", Titulo: "Parcelas", Colunas: colunasParcelas}
	abatido, saldo := new(big.Rat), new(big.Rat)
	for _, x := range pl.p.parcelas {
		for _, tr := range pl.c.linhas[x.numero] {
			t.Linhas = append(t.Linhas, motor.Linha{Valores: valoresDoTrecho(tr), Marca: motor.MarcaNormal})
			abatido.Add(abatido, tr.abatido)
			if tr.saldo != nil {
				saldo.Add(saldo, tr.saldo)
			}
		}
	}
	t.Totais = map[string]*string{"abatido": motor.Texto(moeda(abatido)), "saldo": motor.Texto(moeda(saldo))}
	return t
}

func valoresDoTrecho(tr trecho) map[string]*string {
	a := tr.a
	v := map[string]*string{
		"parcela": motor.Texto(strconv.Itoa(tr.parcela.numero)), "descricao": motor.Texto(a.Saldo.Descricao),
		"valorOriginal": motor.Texto(moeda(a.Saldo.Valor)), "inicioCorrecao": dataTexto(a.Saldo.InicioCorrecao),
		"indices": resumoDe(a.Criterios, "correcao"), "fator": motor.Texto(fator(a.Fator)),
		"corrigido": motor.Texto(moeda(a.Corrigido)), "inicioJuros": dataTexto(a.Saldo.InicioJuros),
		"taxas": resumoDe(a.Criterios, "juros"), "jurosPercentual": motor.Texto(percentual(a.JurosPercentual)),
		"juros": motor.Texto(moeda(a.Juros)), "corrigidoMaisJuros": motor.Texto(moeda(a.Total)),
		"ate": dataTexto(a.Ate), "abatido": motor.Texto(moeda(tr.abatido)), "saldo": nil,
	}
	if tr.saldo != nil {
		v["saldo"] = motor.Texto(moeda(tr.saldo))
	}
	if tr.juros {
		v["taxas"], v["jurosPercentual"] = nil, nil
	}
	return v
}

// resumoDe junta, em poucas palavras, os índices ou as taxas que os critérios do saldo usaram.
func resumoDe(cs []motor.Criterio, prefixo string) *string {
	var partes []string
	for _, c := range cs {
		if !strings.HasPrefix(c.Chave, prefixo) {
			continue
		}
		curto, _, _ := strings.Cut(c.Escolha, ",")
		curto, _, _ = strings.Cut(curto, " (")
		partes = append(partes, curto)
	}
	if len(partes) == 0 {
		return nil
	}
	return motor.Texto(strings.Join(partes, "; "))
}

var colunasCustas = []motor.Coluna{
	{Chave: "data", Rotulo: "Desembolso", Tipo: motor.ValorData},
	{Chave: "valor", Rotulo: "Valor", Tipo: motor.ValorMoeda, Somar: true},
	{Chave: "indices", Rotulo: "Índice(s)", Tipo: motor.ValorTexto},
	{Chave: "fator", Rotulo: "Fator acumulado", Tipo: motor.ValorFator},
	{Chave: "corrigido", Rotulo: "Corrigido", Tipo: motor.ValorMoeda, Somar: true},
}

func (pl planilha) tabelaCustas() motor.Tabela {
	t := motor.Tabela{Chave: "custas", Titulo: "Custas e despesas", Colunas: colunasCustas}
	for _, a := range pl.e.custas {
		t.Linhas = append(t.Linhas, motor.Linha{Marca: motor.MarcaNormal, Valores: map[string]*string{
			"data": dataTexto(a.Saldo.InicioCorrecao), "valor": motor.Texto(moeda(a.Saldo.Valor)),
			"indices": resumoDe(a.Criterios, "correcao"), "fator": motor.Texto(fator(a.Fator)),
			"corrigido": motor.Texto(moeda(a.Total))}})
	}
	return t
}
