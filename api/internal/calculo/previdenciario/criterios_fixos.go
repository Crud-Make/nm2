package previdenciario

import (
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// escolhido é o valor do critério depois de aplicado o padrão.
func escolhido(p pedido, c criterio) string {
	se := func(cond bool, sim, nao string) string {
		if cond {
			return sim
		}
		return nao
	}
	switch c.chave {
	case "posAgosto2025":
		return string(p.posAgo)
	case "termoInicialJuros":
		return se(p.f.TermoInicialJuros == jurosDoTitulo, jurosDoTitulo, jurosDaCitacao)
	case "proRataPontas":
		return se(p.proRata, proRata, integral)
	case "primeiroReajuste":
		return se(p.reajusteProp, proRata, integral)
	case "jurosAntesDaCitacao":
		return se(p.soAposCitacao, aposCitacao, desdeCompetencia)
	case "honorariosMarco":
		return se(p.f.HonorariosMarco == marcoAcordao, marcoAcordao, marcoSentenca)
	case "arredondamento":
		return se(p.truncar, truncar, arredondar)
	case "decimoAnoFinal":
		return se(p.decimoProp, proporcional, soDezembro)
	}
	return c.padrao
}

// criteriosFixos são as decisões sem opção no formulário ou resolvidas por outros campos (D2, D6, D8, D10, D12).
func criteriosFixos(p pedido) []motor.Criterio {
	natureza := motor.Criterio{Chave: "natureza", Rotulo: "D2 · Natureza do benefício",
		Escolha: "Previdenciário: INPC, com 13º", Fonte: "Lei 8.213/91, arts. 40 e 41-A", Padrao: true}
	if p.assistencial {
		natureza.Escolha, natureza.Fonte, natureza.Padrao = "Assistencial (BPC/LOAS): 1 salário mínimo, sem 13º; "+
			"IPCA-E, SELIC e IPCA-15 + taxa legal", "Lei 8.742/93, art. 20; Manual CJF 4.3.1.1, Nota 3", false
	}
	prescricao := motor.Criterio{Chave: "prescricao", Rotulo: "D6 · Prescrição",
		Escolha: "5 anos antes do ajuizamento", Fonte: "Lei 8.213/91, art. 103, par. único; Súmula 85 STJ", Padrao: true}
	switch {
	case p.f.Incapaz:
		prescricao.Escolha, prescricao.Padrao = "Não corre contra incapaz", false
	case !p.der.IsZero():
		prescricao.Escolha = "5 anos antes do ajuizamento, suspensa de " + p.f.DER + " a " + p.f.DecisaoAdministrativa
		prescricao.Fonte += "; Decreto 20.910/32, art. 4º"
	}
	rpv := motor.Criterio{Chave: "renunciaExcedente", Rotulo: "D10 · Teto da RPV",
		Escolha: "60 salários mínimos do mês da conta, sem renúncia", Fonte: "Lei 10.259/2001, art. 17, §§1º e 4º",
		Padrao: !p.f.RenunciaExcedente}
	if p.f.RenunciaExcedente {
		rpv.Escolha = "60 salários mínimos do mês da conta, com renúncia ao excedente"
	}
	out := []motor.Criterio{natureza, prescricao,
		{Chave: "desconto", Rotulo: "D8 · Desconto do já recebido", Escolha: "Mês a mês, nunca abaixo de zero",
			Fonte: "Tema 1.207 STJ; Manual CJF 4.3.1.1, Nota 6", Padrao: true},
		rpv,
		{Chave: "deflacao", Rotulo: "D12 · Deflação", Escolha: "Considerada, com o valor nominal como piso",
			Fonte: "Manual CJF 4.1.2.2 (REsp 1.265.580)", Padrao: true},
	}
	if !p.assistencial {
		out = append(out, criterioDoPiso(p))
	}
	if p.honorarios != nil {
		out = append(out, motor.Criterio{Chave: "honorariosPercentual", Rotulo: "D9 · Honorários sucumbenciais",
			Escolha: texto(p.honorarios, 2, false) + "% do título", Fonte: "Súmula 111 STJ; Manual CJF 4.3.3", Padrao: true})
	}
	return out
}

// criterioDoPiso diz se a renda foi segurada no salário mínimo do mês (D15).
func criterioDoPiso(p pedido) motor.Criterio {
	c := motor.Criterio{Chave: "podeSerMenorQueOMinimo", Rotulo: "D15 · Piso do salário mínimo",
		Escolha: "Aplicado: a renda nunca fica abaixo do mínimo do mês", Fonte: fontePiso, Padrao: true}
	if p.f.PodeSerMenorQueOMinimo {
		c.Escolha, c.Fonte, c.Padrao = "Não aplicado: o benefício pode ser menor que o mínimo", fonteSemPiso, false
	}
	return c
}
