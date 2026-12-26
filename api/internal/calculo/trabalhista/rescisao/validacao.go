package rescisao

import (
	"fmt"
	"math/big"
	"slices"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// rubricasDoTRCT são as rubricas que o termo de rescisão pode ter pago.
var rubricasDoTRCT = []string{RubricaSaldoSalario, RubricaAvisoPrevio, RubricaDecimoTerceiro, RubricaFeriasVencidas,
	RubricaFeriasProporcionais, RubricaTercoFerias, RubricaIndenizacao479, RubricaFGTSRescisorio, RubricaMultaFGTS,
	RubricaMulta477, RubricaMulta467}

// erro monta o ErroDeCampo (422, cenário 4).
func erro(campo, motivo string) error { return &motor.ErroDeCampo{Campo: campo, Motivo: motivo} }

// negativo diz se o valor informado é menor que zero.
func negativo(x *big.Rat) bool { return x != nil && x.Sign() < 0 }

// validarContrato confere o que a rescisão usa do contrato.
func validarContrato(c verba.Contrato) error {
	switch {
	case c.Admissao.IsZero():
		return erro("dataAdmissao", "obrigatória")
	case c.Dispensa.IsZero():
		return erro("dataDispensa", "obrigatória")
	case c.Dispensa.Before(c.Admissao):
		return erro("dataDispensa", "antes da admissão")
	}
	if _, ok := matriz[c.Modalidade]; !ok {
		return erro("modalidade", "modalidade de rescisão desconhecida: "+c.Modalidade)
	}
	for mes, v := range c.Salarios {
		if v == nil || v.Sign() < 0 {
			return erro("salarios", "salário inválido em "+mes)
		}
	}
	if salarioEm(c, c.Dispensa) == nil {
		return erro("salarios", "sem salário até a competência da dispensa")
	}
	return validarAviso(c)
}

// validarAviso confere o tipo de aviso contra a modalidade (§2.1: no pedido o aviso é do empregado).
func validarAviso(c verba.Contrato) error {
	if !slices.Contains([]string{AvisoIndenizado, AvisoTrabalhado, AvisoDispensado, AvisoNaoCumprido}, c.Aviso) {
		return erro("avisoPrevio", "tipo de aviso desconhecido: "+c.Aviso)
	}
	if c.Modalidade == PedidoDemissao && c.Aviso == AvisoIndenizado {
		return erro("avisoPrevio", "no pedido de demissão o aviso é do empregado: trabalhado, dispensado ou não cumprido")
	}
	if matriz[c.Modalidade].avisoDoEmpregador && c.Aviso == AvisoNaoCumprido {
		return erro("avisoPrevio", "nesta modalidade o aviso é devido pelo empregador")
	}
	return nil
}

// validarEntrada confere os campos próprios da rescisão.
func validarEntrada(c verba.Contrato, e Entrada) error {
	if err := validarFerias(c, e.Ferias); err != nil {
		return err
	}
	for i, d := range e.DecimosPagos {
		if d.Ano < c.Dispensa.Year() || d.Ano > c.Dispensa.Year()+1 {
			return erro(fmt.Sprintf("decimosPagos[%d].ano", i), "só o ano da rescisão (ou o seguinte, pela projeção)")
		}
		if d.Valor == nil || d.Valor.Sign() < 0 {
			return erro(fmt.Sprintf("decimosPagos[%d].valor", i), "valor inválido")
		}
	}
	for i, p := range e.PagoTRCT {
		if !slices.Contains(rubricasDoTRCT, p.Rubrica) {
			return erro(fmt.Sprintf("pagoTrct[%d].rubrica", i), "rubrica desconhecida: "+p.Rubrica)
		}
		if p.Valor == nil || p.Valor.Sign() < 0 {
			return erro(fmt.Sprintf("pagoTrct[%d].valor", i), "valor inválido")
		}
	}
	return validarDemais(c, e)
}

// validarDemais confere valores, datas e escolhas avulsas.
func validarDemais(c verba.Contrato, e Entrada) error {
	switch {
	case negativo(e.FGTSDepositado):
		return erro("fgtsDepositado", "negativo")
	case e.DiferencasFGTS && e.FGTSDepositado == nil:
		return erro("fgtsDepositado", "obrigatório para as diferenças de FGTS (0 se nada foi depositado)")
	case e.DiferencasFGTS && salarioEm(c, c.Admissao) == nil:
		return erro("salarios", "sem salário na competência da admissão, necessário às diferenças de FGTS")
	case negativo(e.MediaVariaveis):
		return erro("mediaVariaveis", "negativa")
	case negativo(e.DanoMoral):
		return erro("danoMoral.valor", "negativo")
	case e.DanoMoral != nil && e.DanoMoral.Sign() > 0 && e.DataArbitramento.IsZero():
		return erro("danoMoral.dataArbitramento", "obrigatória com o valor do dano moral")
	case !e.DataPagamentoRescisorias.IsZero() && e.DataPagamentoRescisorias.Before(c.Dispensa):
		return erro("dataPagamentoRescisorias", "antes da dispensa")
	case c.Modalidade == RescisaoAntecipada && !e.FimDoPrazo.After(c.Dispensa):
		return erro("fimDoPrazo", "obrigatório e depois da dispensa na rescisão antecipada")
	case !slices.Contains([]string{"", AvisoPedidoFixo30, AvisoPedidoProporcional}, e.AvisoPedidoDemissao):
		return erro("avisoPedidoDemissao", "escolha desconhecida")
	case !slices.Contains([]string{"", Projecao484AMetade, Projecao484AIntegral}, e.Projecao484A):
		return erro("projecao484A", "escolha desconhecida")
	case !slices.Contains([]string{"", BaseMulta477Salario, BaseMulta477Remuneracao}, e.BaseMulta477):
		return erro("baseMulta477", "escolha desconhecida")
	}
	return nil
}

// validarFerias confere que cada período informado começa num aniversário da admissão.
func validarFerias(c verba.Contrato, ps []PeriodoDeFerias) error {
	for i, p := range ps {
		if p.Faltas < 0 {
			return erro(fmt.Sprintf("ferias[%d].faltas", i), "negativas")
		}
		if indiceDoPeriodo(c.Admissao, p.Inicio) < 0 || p.Inicio.After(c.Dispensa) {
			return erro(fmt.Sprintf("ferias[%d].inicio", i), "não é início de período aquisitivo deste contrato")
		}
	}
	return nil
}

// indiceDoPeriodo é o número do aquisitivo que começa em inicio (0 = admissão), ou -1.
func indiceDoPeriodo(admissao, inicio time.Time) int {
	for k := 0; !maisMeses(dia(admissao), 12*k).After(dia(inicio)); k++ {
		if maisMeses(dia(admissao), 12*k).Equal(dia(inicio)) {
			return k
		}
	}
	return -1
}
