package civelatualizacao

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

const fonteTitulo = "título executivo (coisa julgada)"

var rotuloDaNatureza = map[string]string{
	contratualLiquida: "Contratual líquida", contratualIliquida: "Contratual ilíquida", extracontratual: "Extracontratual",
	danoMoral: "Dano moral", tituloExtrajudicial: "Título extrajudicial",
}

// criterios monta o quadro "Critérios adotados": termos da natureza, o que cada saldo usou e os encargos.
func (pl planilha) criterios() []motor.Criterio {
	p := pl.p
	padrao := termosPadrao[p.natureza]
	out := []motor.Criterio{
		{Chave: "natureza", Rotulo: "Natureza da dívida", Escolha: rotuloDaNatureza[p.natureza], Fonte: padrao[1].fonte, Padrao: true},
		{Chave: "termo_correcao", Rotulo: "Termo inicial da correção", Escolha: "desde o " + padrao[0].rotulo,
			Fonte: padrao[0].fonte, Padrao: true},
		{Chave: "termo_juros", Rotulo: "Termo inicial dos juros", Escolha: "desde o " + padrao[1].rotulo,
			Fonte: padrao[1].fonte, Padrao: true},
	}
	for _, x := range p.parcelas {
		out = append(out, termosDoTitulo(x)...)
	}
	out = append(out, pl.criteriosDaAtualizacao()...)
	return append(out, pl.criteriosDosEncargos()...)
}

func termosDoTitulo(x parcela) []motor.Criterio {
	var out []motor.Criterio
	if x.correcaoTitulo {
		out = append(out, motor.Criterio{Chave: fmt.Sprintf("termo_correcao_parcela_%d", x.numero),
			Rotulo: fmt.Sprintf("Parcela %d: início da correção", x.numero), Escolha: dataBR(x.inicioCorrecao),
			Fonte: fonteTitulo, PorForcaDoTitulo: true})
	}
	if x.jurosDoTitulo {
		out = append(out, motor.Criterio{Chave: fmt.Sprintf("termo_juros_parcela_%d", x.numero),
			Rotulo: fmt.Sprintf("Parcela %d: início dos juros", x.numero), Escolha: dataBR(x.inicioJuros),
			Fonte: fonteTitulo, PorForcaDoTitulo: true})
	}
	return out
}

// criteriosDaAtualizacao junta, sem repetir, os critérios que a peça comum usou em cada saldo e nas custas.
func (pl planilha) criteriosDaAtualizacao() []motor.Criterio {
	var out []motor.Criterio
	juntar := func(cs []motor.Criterio) {
		for _, c := range cs {
			if !slices.ContainsFunc(out, func(o motor.Criterio) bool { return o.Chave == c.Chave }) {
				out = append(out, c)
			}
		}
	}
	for _, x := range pl.p.parcelas {
		for _, tr := range pl.c.linhas[x.numero] {
			juntar(tr.a.Criterios)
		}
	}
	for _, a := range pl.e.custas {
		juntar(a.Criterios)
	}
	return out
}

func (pl planilha) criteriosDosEncargos() []motor.Criterio {
	p, e := pl.p, pl.e
	var out []motor.Criterio
	if len(p.pagamentos) > 0 {
		escolha := "primeiro nos juros vencidos, depois no capital; na parcela mais antiga"
		if p.imputacao == capitalPrimeiro {
			escolha = "no capital (estipulação em contrário ou quitação por conta do capital); na parcela mais antiga"
		}
		out = append(out, motor.Criterio{Chave: "imputacao", Rotulo: "Imputação dos pagamentos", Escolha: escolha,
			Fonte: fonte354 + "; CC art. 355", Padrao: p.imputacao == jurosPrimeiro})
	}
	if p.honorarios != nil {
		base := "sobre o subtotal (condenação atualizada)"
		if p.baseHon == baseCausa {
			base = "sobre o valor da causa corrigido desde " + dataBR(p.causa.data)
		}
		out = append(out, motor.Criterio{Chave: "honorarios", Rotulo: "Honorários sucumbenciais",
			Escolha: strings.Replace(percentual(p.honorarios), ".", ",", 1) + "% " + base, Fonte: fonte85,
			Padrao: p.baseHon == baseCondenacao})
	}
	if p.multa523 {
		out = append(out, criterios523(p, e)...)
	}
	return out
}

func criterios523(p pedido, e encargos) []motor.Criterio {
	escolha := "não incluídos: prazo ainda não escoado"
	if e.aplica523 {
		escolha = "incluídos: prazo escoado"
	}
	base := "débito atualizado + custas, sem os honorários sucumbenciais"
	if p.base523 == comHonorarios {
		base = "débito atualizado + custas + honorários sucumbenciais"
	}
	if e.foraDoPrazo.Sign() > 0 {
		base += "; somados R$ " + moeda(e.foraDoPrazo) + " pagos depois do prazo, só corrigidos: apenas o pago no prazo reduz a base (§2º)"
	}
	return []motor.Criterio{
		{Chave: "prazo523", Rotulo: "Multa e honorários do art. 523", Fonte: fonte523 + "; CPC arts. 219, 220 e 224",
			Escolha: fmt.Sprintf("intimação em %s; 15 dias úteis vencem em %s (feriados nacionais e recesso do art. 220; "+
				"feriados locais não contados); %s", dataBR(p.intimacao), dataBR(e.vencimento), escolha), Padrao: true},
		{Chave: "base523", Rotulo: "Base do art. 523", Escolha: base, Fonte: fonte523 + "; civel-e-alimentos.md A.8",
			Padrao: p.base523 == semHonorarios},
	}
}
