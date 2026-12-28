package rescisao

import (
	"math/big"
	"time"
)

// Rubricas das parcelas que a rescisão devolve (Parcela.Rubrica e PagoNoTRCT.Rubrica).
const (
	RubricaSaldoSalario        = "saldo_salario"
	RubricaAvisoPrevio         = "aviso_previo"
	RubricaDescontoAviso       = "desconto_aviso_previo"
	RubricaDecimoTerceiro      = "decimo_terceiro"
	RubricaFeriasVencidas      = "ferias_vencidas"
	RubricaFeriasProporcionais = "ferias_proporcionais"
	RubricaTercoFerias         = "terco_ferias"
	RubricaIndenizacao479      = "indenizacao_479"
	RubricaFGTSRescisorio      = "fgts_rescisorio"
	RubricaDiferencasFGTS      = "diferencas_fgts"
	RubricaMultaFGTS           = "multa_fgts"
	RubricaMulta477            = "multa_477"
	RubricaMulta467            = "multa_467"
	RubricaDanoMoral           = "dano_moral"
)

// Escolhas do advogado (trabalhista.md §8); o texto vazio vale o padrão, o primeiro de cada par.
const (
	AvisoPedidoFixo30          = "fixo_30"      // §8 #4, padrão
	AvisoPedidoProporcional    = "proporcional" // §8 #4
	Projecao484AMetade         = "metade"       // §8 #5, padrão
	Projecao484AIntegral       = "integral"     // §8 #5
	BaseMulta477Salario        = "salario"      // §8 #6, padrão
	BaseMulta477Remuneracao    = "remuneracao"  // §8 #6
	diasDoAvisoDoPedido        = 30
	prazoDePagamentoRescisorio = 10 // CLT art. 477 §6º
)

// Entrada é o que a rescisão precisa além do verba.Contrato.
type Entrada struct {
	// Ferias é a situação de cada período aquisitivo; período completo que não estiver aqui é tratado como não
	// gozado e não pago (padrão registrado no critério). O período em curso entra aqui só para informar faltas.
	Ferias []PeriodoDeFerias
	// DecimosPagos são os adiantamentos do 13º já pagos, por ano; abatidos do 13º proporcional daquele ano.
	DecimosPagos []DecimoPago
	// FGTSDepositado é o total depositado na conta vinculada durante o contrato (extrato para fins rescisórios);
	// nil deixa a multa do FGTS sem calcular, com o motivo no critério.
	FGTSDepositado *big.Rat
	// DiferencasFGTS pede as diferenças do FGTS do contrato: 8% sobre os salários e 13º devidos, menos o depositado.
	DiferencasFGTS bool
	// PagoTRCT são os valores já pagos no termo de rescisão, por rubrica; viram linhas negativas da mesma rubrica.
	PagoTRCT []PagoNoTRCT
	// DataPagamentoRescisorias é o dia em que as rescisórias foram pagas; zero = não pagas (multa 477 §8º devida).
	DataPagamentoRescisorias time.Time
	// PrescricaoQuinquenal é a opção da liquidação: as férias prescritas saem também da base da multa 467.
	PrescricaoQuinquenal bool
	// Multa467 marca que as rescisórias incontroversas não foram pagas na primeira audiência (CLT art. 467).
	Multa467 bool
	// Multa467Inclui40 põe a multa do FGTS na base da multa 467 (§8 #7); o padrão do formulário é true.
	Multa467Inclui40 bool
	// DanoMoral é o valor arbitrado; nil ou zero não gera parcela.
	DanoMoral *big.Rat
	// DataArbitramento é o dia do arbitramento do dano moral: início da correção (Súmula 439 TST).
	DataArbitramento time.Time
	// FimDoPrazo é o termo final previsto do contrato a prazo; obrigatório na rescisão antecipada (art. 479).
	FimDoPrazo time.Time
	// AvisoPedidoDemissao: AvisoPedidoFixo30 ou AvisoPedidoProporcional (§8 #4).
	AvisoPedidoDemissao string
	// Projecao484A: Projecao484AMetade ou Projecao484AIntegral, quantos dias do aviso projetam no acordo (§8 #5).
	Projecao484A string
	// BaseMulta477: BaseMulta477Salario ou BaseMulta477Remuneracao (§8 #6).
	BaseMulta477 string
	// MediaVariaveis é a média mensal das parcelas variáveis (HE, adicionais), usada só na base "remuneracao" da
	// multa 477; os reflexos das variáveis em aviso, 13º e férias saem da peça jornada.
	MediaVariaveis *big.Rat
}

// PeriodoDeFerias é um período aquisitivo informado.
type PeriodoDeFerias struct {
	Inicio  time.Time // início do aquisitivo: a admissão ou um aniversário dela
	Gozadas bool      // férias do período já gozadas
	Pagas   bool      // férias do período já pagas; período pago não gera parcela
	Faltas  int       // faltas injustificadas no aquisitivo (CLT art. 130)
}

// DecimoPago é o 13º já pago num ano.
type DecimoPago struct {
	Ano   int
	Valor *big.Rat
}

// PagoNoTRCT é o valor de uma rubrica já pago no termo de rescisão.
type PagoNoTRCT struct {
	Rubrica string // uma das constantes Rubrica*
	Valor   *big.Rat
}
