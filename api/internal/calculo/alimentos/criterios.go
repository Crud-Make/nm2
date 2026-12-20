package alimentos

import (
	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

var opcoesRegime = []motor.Opcao{
	{Valor: civel.RegimeLegal, Rotulo: "Regra legal: SELIC até 29/08/2024; depois IPCA + taxa legal",
		Fonte: "CC, arts. 389 e 406 (Lei 14.905/2024); Res. CMN 5.171/2024; Tema 1.368 STJ"},
	{Valor: civel.RegimeTitulo, Rotulo: "Índice e juros fixados no título", Fonte: "Coisa julgada (regra geral 3)"},
}

var opcoesCorrecao = []motor.Opcao{
	{Valor: "inpc", Rotulo: "INPC", Fonte: "Banco Central, SGS 188"},
	{Valor: "ipca", Rotulo: "IPCA", Fonte: "Banco Central, SGS 433"},
	{Valor: "ipcae", Rotulo: "IPCA-E", Fonte: "Banco Central, SGS 10764"},
	{Valor: "tr", Rotulo: "TR", Fonte: "Banco Central, SGS 7811"},
	{Valor: "nenhuma", Rotulo: "Sem correção"},
}

var opcoesJuros = []motor.Opcao{
	{Valor: "selic", Rotulo: "SELIC", Fonte: "Banco Central, SGS 4390"},
	{Valor: "legal", Rotulo: "Taxa legal", Fonte: "Banco Central, SGS 29543"},
	{Valor: "um_por_cento", Rotulo: "1% ao mês"},
	{Valor: "mensal", Rotulo: "Outra taxa mensal"},
}

func valores(ops []motor.Opcao) []string {
	out := make([]string, 0, len(ops))
	for _, o := range ops {
		out = append(out, o.Valor)
	}
	return out
}

func grupoCriterios() motor.Grupo {
	doTitulo := so("regime", civel.RegimeTitulo)
	return motor.Grupo{Chave: "criterios", Titulo: "Critérios (o título fixou outro?)", Campos: []motor.Campo{
		{Chave: "regime", Rotulo: "Correção e juros", Tipo: campoOpcao, Obrigatorio: true, Padrao: civel.RegimeLegal,
			Opcoes: opcoesRegime, Fonte: opcoesRegime[0].Fonte, Ajuda: "correção e juros desde cada vencimento (CC 397)"},
		{Chave: "correcaoTitulo", Rotulo: "Índice de correção do título", Tipo: campoOpcao, Obrigatorio: true,
			Opcoes: opcoesCorrecao, Condicao: doTitulo},
		{Chave: "jurosTitulo", Rotulo: "Juros do título", Tipo: campoOpcao, Obrigatorio: true, Opcoes: opcoesJuros,
			Condicao: doTitulo},
		{Chave: "jurosMensal", Rotulo: "Taxa mensal de juros do título (%)", Tipo: campoPercentual, Obrigatorio: true,
			Minimo: "0", Maximo: "100", Condicao: so("jurosTitulo", "mensal")},
	}}
}

// validarCriterios leva o bloco do título para os critérios da peça comum do cível.
func validarCriterios(p *pedido) error {
	f := p.f
	regime, err := opcao("regime", f.Regime, civel.RegimeLegal, civel.RegimeLegal, civel.RegimeTitulo)
	if err != nil {
		return err
	}
	p.criterios = civel.Criterios{Regime: regime, Hoje: p.hoje}
	if regime == civel.RegimeLegal {
		return nil
	}
	if p.criterios.CorrecaoTitulo, err = opcao("correcaoTitulo", f.CorrecaoTitulo, "", valores(opcoesCorrecao)...); err != nil {
		return err
	}
	if p.criterios.JurosTitulo, err = opcao("jurosTitulo", f.JurosTitulo, "", valores(opcoesJuros)...); err != nil {
		return err
	}
	switch {
	case p.criterios.CorrecaoTitulo == "":
		return erro("correcaoTitulo", "obrigatório quando o título fixou o critério")
	case p.criterios.JurosTitulo == "":
		return erro("jurosTitulo", "obrigatório quando o título fixou o critério")
	case p.criterios.JurosTitulo != "mensal":
		return nil
	}
	taxa, ok := f.JurosMensal.rat()
	switch {
	case !ok:
		return erro("jurosMensal", "valor inválido")
	case taxa == nil:
		return erro("jurosMensal", "obrigatório")
	case taxa.Sign() < 0:
		return erro("jurosMensal", "não pode ser negativo")
	}
	p.criterios.JurosMensal = taxa
	return nil
}
