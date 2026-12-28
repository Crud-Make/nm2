package trabalhista

import (
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/rescisao"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// lerRescisao valida o que já foi pago e as escolhas das verbas rescisórias (§1.1, §1.2 e §8, itens 4 a 7).
func lerRescisao(f formulario, c verba.Contrato) (rescisao.Entrada, error) {
	e := rescisao.Entrada{DiferencasFGTS: f.PedidoDiferencasFGTS, Multa467: f.PedidoMulta467,
		PrescricaoQuinquenal: verdade(f.PrescricaoQuinquenal, true)}
	var err error
	if e.Ferias, err = lerFerias(f, c); err != nil {
		return e, err
	}
	if e.DecimosPagos, err = lerDecimos(f); err != nil {
		return e, err
	}
	if e.PagoTRCT, err = lerTRCT(f); err != nil {
		return e, err
	}
	if e.FGTSDepositado, err = valor("fgtsDepositado", f.FGTSDepositado, false); err != nil {
		return e, err
	}
	if e.DataPagamentoRescisorias, err = data("dataPagamentoRescisorias", f.DataPagamentoRescisorias, false); err != nil {
		return e, err
	}
	if !e.DataPagamentoRescisorias.IsZero() && e.DataPagamentoRescisorias.Before(c.Dispensa) {
		return e, erro("dataPagamentoRescisorias", "pagamento antes da dispensa")
	}
	if err = lerEscolhasRescisao(f, c, &e); err != nil {
		return e, err
	}
	return e, lerDanoMoral(f, c, &e)
}

func lerEscolhasRescisao(f formulario, c verba.Contrato, e *rescisao.Entrada) error {
	var err error
	if e.AvisoPedidoDemissao, err = escolha("avisoPedidoDemissao", f.AvisoPedidoDemissao); err != nil {
		return err
	}
	if e.Projecao484A, err = escolha("projecao484A", f.Projecao484A); err != nil {
		return err
	}
	if e.BaseMulta477, err = escolha("baseMulta477", f.BaseMulta477); err != nil {
		return err
	}
	inclui, err := escolha("multa467Inclui40", f.Multa467Inclui40)
	if err != nil {
		return err
	}
	e.Multa467Inclui40 = inclui == "sim"
	if e.BaseMulta477 == rescisao.BaseMulta477Remuneracao {
		if e.MediaVariaveis, err = valor("mediaVariaveis", f.MediaVariaveis, true); err != nil {
			return err
		}
	}
	if c.Modalidade != "rescisao_antecipada_prazo_empregador" {
		return nil
	}
	if e.FimDoPrazo, err = data("fimDoPrazo", f.FimDoPrazo, true); err != nil {
		return err
	}
	if !e.FimDoPrazo.After(c.Dispensa) {
		return erro("fimDoPrazo", "o termo final previsto deve ser depois da dispensa")
	}
	return nil
}

// escolha lê uma decisão do §8: vazio é o padrão (a primeira opção).
func escolha(chave, valor string) (string, error) {
	d := decisaoDe(chave)
	return opcao(chave, valor, d.opcoes[0].Valor, d.opcoes)
}

func lerFerias(f formulario, c verba.Contrato) ([]rescisao.PeriodoDeFerias, error) {
	out := make([]rescisao.PeriodoDeFerias, 0, len(f.Ferias))
	for i, x := range f.Ferias {
		inicio, err := data(item("ferias", i, "inicio"), x.Inicio, true)
		if err != nil {
			return nil, err
		}
		if inicio.Before(c.Admissao) || inicio.After(c.Dispensa) {
			return nil, erro(item("ferias", i, "inicio"), "período aquisitivo fora do contrato")
		}
		faltas, err := inteiro(item("ferias", i, "faltas"), x.Faltas, false)
		if err != nil {
			return nil, err
		}
		out = append(out, rescisao.PeriodoDeFerias{Inicio: inicio, Gozadas: x.Gozadas, Pagas: x.Pagas, Faltas: faltas})
	}
	return out, nil
}

func lerDecimos(f formulario) ([]rescisao.DecimoPago, error) {
	out := make([]rescisao.DecimoPago, 0, len(f.DecimosPagos))
	for i, x := range f.DecimosPagos {
		ano, err := inteiro(item("decimosPagos", i, "ano"), x.Ano, true)
		if err != nil {
			return nil, err
		}
		v, err := valor(item("decimosPagos", i, "valor"), x.Valor, true)
		if err != nil {
			return nil, err
		}
		out = append(out, rescisao.DecimoPago{Ano: ano, Valor: v})
	}
	return out, nil
}

func lerTRCT(f formulario) ([]rescisao.PagoNoTRCT, error) {
	out := make([]rescisao.PagoNoTRCT, 0, len(f.TRCT))
	for i, x := range f.TRCT {
		if x.Rubrica == "" {
			return nil, erro(item("trct", i, "rubrica"), "obrigatório")
		}
		r, err := opcao(item("trct", i, "rubrica"), x.Rubrica, "", opcoesRubrica)
		if err != nil {
			return nil, err
		}
		v, err := valor(item("trct", i, "valor"), x.Valor, true)
		if err != nil {
			return nil, err
		}
		out = append(out, rescisao.PagoNoTRCT{Rubrica: r, Valor: v})
	}
	return out, nil
}

func lerDanoMoral(f formulario, c verba.Contrato, e *rescisao.Entrada) error {
	if !f.PedidoDanoMoral {
		return nil
	}
	var err error
	if e.DanoMoral, err = positivo("valorDanoMoral", f.ValorDanoMoral); err != nil {
		return err
	}
	if e.DataArbitramento, err = data("dataArbitramento", f.DataArbitramento, true); err != nil {
		return err
	}
	if e.DataArbitramento.Before(c.Ajuizamento) || e.DataArbitramento.After(c.DataCalculo) {
		return erro("dataArbitramento", "arbitramento fora do período entre o ajuizamento e a data do cálculo")
	}
	return nil
}
