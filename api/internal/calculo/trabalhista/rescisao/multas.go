package rescisao

import (
	"math/big"
	"strconv"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// indenizacao479 lança metade da remuneração até o termo do contrato a prazo (CLT art. 479).
func (k *calculo) indenizacao479() {
	if k.c.Modalidade != RescisaoAntecipada {
		return
	}
	dias := diasEntre(dia(k.c.Dispensa).AddDate(0, 0, 1), k.e.FimDoPrazo)
	k.rescisoria(RubricaIndenizacao479, "Indenização da rescisão antecipada do contrato a prazo",
		strconv.Itoa(dias)+" dias × 1/2", vezes(porDia(k.salario, dias), fracao(1, 2)), indenizatoria, "CLT art. 479")
}

// multa477 lança um salário se as rescisórias não foram pagas em 10 dias do término (CLT art. 477 §§6º e 8º).
func (k *calculo) multa477() {
	pago := k.e.DataPagamentoRescisorias
	if !pago.IsZero() && !dia(pago).After(k.vencimento) {
		k.criterio("multa_477", "Multa do art. 477 §8º", "não devida: pagas até "+k.vencimento.Format("02/01/2006"),
			"CLT art. 477 §§6º e 8º", true, false)
		return
	}
	base, escolha := k.salario, "um salário contratual"
	if k.e.BaseMulta477 == BaseMulta477Remuneracao {
		base, escolha = new(big.Rat).Add(k.salario, valorOuZero(k.e.MediaVariaveis)), "uma remuneração (com médias)"
	}
	motivo := "rescisórias não pagas"
	if !pago.IsZero() {
		motivo = "pagas em " + pago.Format("02/01/2006")
	}
	k.rescisoria(RubricaMulta477, "Multa do art. 477 §8º da CLT", "1 salário", base, indenizatoria,
		"CLT art. 477 §8º; Súmula 462 TST")
	k.criterio("multa_477", "Multa do art. 477 §8º", escolha+" ("+motivo+"; prazo "+k.vencimento.Format("02/01/2006")+
		")", "trabalhista.md §8 #6; CLT art. 477 §§6º e 8º", k.e.BaseMulta477 != BaseMulta477Remuneracao, false)
}

// multa467 lança 50% das rescisórias incontroversas, líquidas do TRCT (CLT art. 467).
func (k *calculo) multa467() {
	if !k.e.Multa467 {
		return
	}
	rubricas := []string{RubricaSaldoSalario, RubricaAvisoPrevio, RubricaDecimoTerceiro, RubricaFeriasVencidas,
		RubricaFeriasProporcionais, RubricaTercoFerias}
	escolha := "50% de saldo, aviso, 13º, férias e 1/3"
	if k.e.Multa467Inclui40 {
		rubricas, escolha = append(rubricas, RubricaMultaFGTS), escolha+" e multa do FGTS"
	}
	base := k.liquido(rubricas...)
	if base.Sign() > 0 {
		k.rescisoria(RubricaMulta467, "Multa do art. 467 da CLT", "50%", vezes(base, fracao(1, 2)), indenizatoria,
			"CLT art. 467")
	}
	k.criterio("multa_467", "Multa do art. 467", escolha+", líquidos do TRCT", "trabalhista.md §8 #7; CLT art. 467",
		k.e.Multa467Inclui40, false)
}

// danoMoral lança o valor arbitrado, corrigido desde o arbitramento (Súmula 439 TST; trabalhista.md §4).
func (k *calculo) danoMoral() {
	if k.e.DanoMoral == nil || k.e.DanoMoral.Sign() == 0 {
		return
	}
	k.parcela(verba.Parcela{Rubrica: RubricaDanoMoral, Descricao: "Indenização por dano moral",
		Competencia: competencia(k.e.DataArbitramento), Vencimento: dia(k.e.DataArbitramento), Quantidade: "arbitrado",
		Valor: k.e.DanoMoral, Fundamento: "CF art. 5º V e X; CLT art. 223-G; Súmula 439 TST"}, indenizatoria)
}

// valorOuZero devolve o valor ou zero.
func valorOuZero(x *big.Rat) *big.Rat {
	if x == nil {
		return new(big.Rat)
	}
	return x
}
