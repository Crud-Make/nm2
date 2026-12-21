package liquidacao

import (
	"math/big"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Resultado é a liquidação pronta para a planilha (trabalhista.md §9): valores exatos, arredondados ao centavo.
type Resultado struct {
	Parcelas []Liquidada // na ordem recebida; as prescritas vêm marcadas, com valores zerados
	Totais   Totais
	INSS     []INSSDaCompetencia // memória do INSS do empregado, por competência (vazio se recusado)
	IRRF     []IRRFDoRRA         // memória do RRA: normal e 13º (vazio se recusado ou sem IR)
	// Patronal é a cota do empregador (20%, Lei 8.212 art. 22 I), só informativa; nil se omitida ou Simples.
	Patronal  *big.Rat
	Criterios []motor.Criterio
	Indices   []motor.Indice
	Avisos    []string
}

// Liquidada é uma parcela atualizada.
type Liquidada struct {
	Parcela   int      // índice em ps
	Nominal   *big.Rat // valor original
	Fator     *big.Rat // fator de correção acumulado (sem juros), exato
	Corrigido *big.Rat // nominal × fator
	Correcao  *big.Rat // corrigido − nominal
	Juros     *big.Rat // TR, SELIC e taxa legal (ou juros do título)
	Total     *big.Rat // corrigido + juros
	INSS      *big.Rat // parte do INSS do empregado da competência, rateada pelo valor e atualizada
	IRRF      *big.Rat // parte do IRRF, rateada pela base
	Prescrita bool
	Motivo    string // por que prescreveu: "quinquenal" ou "bienal"
}

// Totais da liquidação.
type Totais struct {
	Bruto       *big.Rat // soma dos totais das parcelas não prescritas (FGTS incluído)
	INSS        *big.Rat // INSS do empregado atualizado, deduzido do crédito
	IRRF        *big.Rat
	Liquido     *big.Rat // bruto − INSS − IRRF
	Honorarios  *big.Rat // sucumbenciais (CLT 791-A), percentual sobre o bruto (OJ 348: sem deduzir descontos)
	Total       *big.Rat // líquido + honorários: o que a reclamada paga, sem a cota patronal
	Prescrito   *big.Rat // nominal das parcelas prescritas
	INSSAplicou bool     // falso quando o desconto foi recusado (ano sem tabela conferida) ou desligado
	IRRFAplicou bool
}

// INSSDaCompetencia é uma linha da memória do INSS (Súm. 368 III).
type INSSDaCompetencia struct {
	Competencia string   // aaaa-mm ou aaaa-13
	Deferido    *big.Rat // parcelas salariais nominais da competência
	JaPago      *big.Rat // salário já pago no mês (Contrato.Salarios); zero no 13º
	Base        *big.Rat // deferido + já pago, limitado ao teto
	Devido      *big.Rat // tabela progressiva sobre a base
	JaRetido    *big.Rat // tabela progressiva sobre o já pago
	Desconto    *big.Rat // devido − já retido, nominal
	Atualizado  *big.Rat // desconto atualizado pela mesma razão total/nominal das parcelas da competência
	Tabela      string   // fonte da tabela usada
}

// IRRFDoRRA é uma conta do IRRF: RRA dos anos anteriores (art. 12-A) ou tabela mensal do ano do pagamento, 13º à parte.
type IRRFDoRRA struct {
	Rotulo      string
	Meses       int
	Tributavel  *big.Rat // parcelas tributáveis corrigidas, sem juros (OJ 400)
	INSS        *big.Rat
	Honorarios  *big.Rat // parte proporcional dos honorários contratuais
	Dependentes *big.Rat // dedução por dependente × meses
	Base        *big.Rat
	Reducao     *big.Rat // redução da Lei 15.270/2025 (só na tabela mensal, desde 2026)
	Imposto     *big.Rat
	Tabela      string
}
