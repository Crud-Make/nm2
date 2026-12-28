package prescricaopenal

import (
	"strconv"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// criterios monta o quadro "Critérios adotados" (regra geral 5): cada regra aplicada, com a escolha e a fonte.
func (pl planilha) criterios() []motor.Criterio {
	p := pl.p
	termo := termoInicial(p)
	out := []motor.Criterio{
		{Chave: "contagem", Rotulo: "Contagem do prazo", Escolha: convencaoContagem, Fonte: fonte10, Padrao: true},
		{Chave: "penaMaxima", Rotulo: "Pena máxima em abstrato", Padrao: true, Fonte: fonte109 + ", caput",
			Escolha: "a informada (" + textoPena(p.maxima.emMeses()) + "); causas de aumento ou diminuição só se somadas nela"},
		{Chave: "faixa", Rotulo: "Faixa do art. 109", Padrao: true, Fonte: fonte109,
			Escolha: "pena em anos, meses e dias; os dias contam como fração de mês (30 dias) só para achar a faixa"},
		{Chave: "termoInicial", Rotulo: "Termo inicial (antes da sentença)", Escolha: termo.nome + ": " + dataBR(termo.data),
			Fonte: fonteDoTermo(p), Padrao: true},
		pl.criterioIdade(),
		{Chave: "reincidencia", Rotulo: "Reincidência", Padrao: true, Fonte: fonte110 + ", caput; Súmula 220 STJ",
			Escolha: "aumenta de 1/3 só a executória; não influi na pretensão punitiva"},
		criterioRetroativa(p),
		criterioExecutoria(p),
		{Chave: "interrupcao", Rotulo: "Interrupção", Padrao: true, Fonte: fonte117 + ", §2º",
			Escolha: "o prazo recomeça inteiro do dia do marco; o início do cumprimento para a executória, que só volta " +
				"pelo restante da pena com a fuga ou a revogação (" + fonte113 + ")"},
	}
	if p.acrescimo != nil {
		out = append(out, motor.Criterio{Chave: "continuado", Rotulo: "Crime continuado", Padrao: true,
			Fonte: fonte119 + "; Súmula 497 STF", Escolha: "prazo pela pena de cada crime, sem o acréscimo de " +
				p.acrescimo.RatString() + " da continuidade"})
	}
	return append(out, criteriosDasSuspensoes(p)...)
}

func fonteDoTermo(p pedido) string {
	switch p.tipoFato {
	case tentado:
		return fonte111 + ", II"
	case permanente:
		return fonte111 + ", III"
	case continuado:
		return fonte119 + "; " + fonte111 + ", I"
	case contraMenor:
		lei, desde := leiDosDezoito(p)
		return fonte111 + ", V (" + lei + ", fatos desde " + dataBR(desde) + "); \"proposta a ação\" lido como o " +
			"oferecimento da denúncia ou queixa (escolha do advogado) ou, sem ele, o recebimento"
	}
	return fonte111 + ", I"
}

func (pl planilha) criterioIdade() motor.Criterio {
	c := motor.Criterio{Chave: "reducaoIdade", Rotulo: "Redução pela idade", Padrao: true,
		Fonte: fonte115 + " (Lei 15.160/2025: salvo se o crime envolver violência sexual contra a mulher, fatos desde 04/07/2025)"}
	switch reducaoPelaIdade(pl.p) {
	case semNascimento:
		c.Escolha = "não aplicada: nascimento do réu não informado"
	case semIdade:
		c.Escolha = "não aplicada: réu não era menor de 21 no fato nem maior de 70 na sentença"
	case excecao15160:
		c.Escolha = "não aplicada: crime com violência sexual contra a mulher, fato desde 04/07/2025"
	default:
		motivo := "maior de 70 anos na data da sentença"
		if menorDe21(pl.p) {
			motivo = "menor de 21 anos ao tempo do crime"
		}
		c.Escolha = "prazos pela metade: réu " + motivo
	}
	return c
}

func criterioRetroativa(p pedido) motor.Criterio {
	c := motor.Criterio{Chave: "retroativa", Rotulo: "Retroativa antes da denúncia", Padrao: true,
		Fonte:   fonte110 + ", §1º (Lei 12.234/2010, vigente desde 06/05/2010)",
		Escolha: "sem o período anterior à denúncia ou queixa (fato desde 06/05/2010)"}
	if p.fato.Before(vigencia12234) {
		c.Escolha = "com o período do fato à denúncia (fato anterior à Lei 12.234/2010, que não retroage)"
	}
	return c
}

func criterioExecutoria(p pedido) motor.Criterio {
	c := motor.Criterio{Chave: "termoExecutoria", Rotulo: "Termo inicial da executória", Padrao: true,
		Fonte:   fonte112 + ", I; STF, Tema 788 (ARE 848.107; modulação: trânsito para a acusação depois de 12/11/2020)",
		Escolha: "trânsito em julgado para a acusação (trânsito para a acusação até 12/11/2020)"}
	if p.transitoAcus.After(modulacao788) {
		c.Escolha = "trânsito em julgado para ambas as partes (trânsito para a acusação depois de 12/11/2020)"
	}
	return c
}

func criteriosDasSuspensoes(p pedido) []motor.Criterio {
	var out []motor.Criterio
	for i, s := range p.suspensoes {
		escolha := "de " + dataBR(s.de) + " até " + dataBR(s.ate) + ", inclusive; o prazo retoma de onde parou"
		if s.aberta {
			escolha = "desde " + dataBR(s.de) + ", ainda suspensa na data de referência"
		}
		out = append(out, motor.Criterio{Chave: "suspensao_" + strconv.Itoa(i+1), Rotulo: rotuloSuspensao[s.motivo][0],
			Escolha: escolha, Fonte: rotuloSuspensao[s.motivo][1], Padrao: true})
	}
	if p.limitadas366 {
		out = append(out, motor.Criterio{Chave: "limite366", Rotulo: "Limite da suspensão do art. 366", Padrao: true,
			Fonte:   "Súmula 415 STJ; STF, Tema 438 (RE 600.851)",
			Escolha: "suspensão cortada no prazo da prescrição pela pena máxima; depois disso o prazo volta a correr"})
	}
	return out
}
