// Package rescisao calcula as verbas rescisórias do cálculo trabalhista (spec 094, trabalhista.md §2).
package rescisao

import (
	"fmt"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Calcular devolve as parcelas rescisórias do contrato, em valores nominais ao centavo, com os critérios adotados.
// O que o TRCT já pagou volta como linha negativa da mesma rubrica. Entrada inválida volta como *motor.ErroDeCampo.
func Calcular(c verba.Contrato, e Entrada) ([]verba.Parcela, []motor.Criterio, error) {
	if err := validarContrato(c); err != nil {
		return nil, nil, fmt.Errorf("rescisão: %w", err)
	}
	if err := validarEntrada(c, e); err != nil {
		return nil, nil, fmt.Errorf("rescisão: %w", err)
	}
	k := &calculo{c: c, e: e, r: matriz[c.Modalidade], salario: salarioEm(c, c.Dispensa),
		vencimento: dia(c.Dispensa).AddDate(0, 0, prazoDePagamentoRescisorio)}
	k.gerais()
	k.saldo()
	k.aviso()
	k.decimo()
	k.ferias()
	k.indenizacao479()
	if err := k.encargos(); err != nil {
		return nil, nil, fmt.Errorf("rescisão: %w", err)
	}
	k.danoMoral()
	return k.parcelas, k.criterios, nil
}

// encargos abate o TRCT das verbas e lança FGTS, multa do FGTS e multas 477 e 467, nessa ordem (cada uma usa as
// anteriores já líquidas).
func (k *calculo) encargos() error {
	if err := k.trct(RubricaSaldoSalario, RubricaAvisoPrevio, RubricaDecimoTerceiro, RubricaFeriasVencidas,
		RubricaFeriasProporcionais, RubricaTercoFerias, RubricaIndenizacao479); err != nil {
		return err
	}
	devido := k.diferencasFGTS()
	rescisorio := k.fgtsRescisorio()
	if err := k.trct(RubricaFGTSRescisorio); err != nil {
		return err
	}
	k.multaFGTS(devido, rescisorio)
	if err := k.trct(RubricaMultaFGTS); err != nil {
		return err
	}
	k.multa477()
	if err := k.trct(RubricaMulta477); err != nil {
		return err
	}
	k.multa467()
	return k.trct(RubricaMulta467)
}

// gerais registra os critérios que valem para toda a rescisão.
func (k *calculo) gerais() {
	k.criterio("modalidade", "Modalidade da rescisão", k.c.Modalidade, "trabalhista.md §2.1; "+k.r.fundamento, true,
		false)
	k.criterio("remuneracao", "Remuneração das rescisórias", "salário-base da competência da dispensa ("+
		k.salario.FloatString(2)+"); reflexos das variáveis calculados à parte", "CLT art. 487 §5º (HE habituais); média de 12 meses das demais variáveis: praxe", true, false)
	k.criterio("vencimento", "Época própria das rescisórias", "término + 10 dias: "+k.vencimento.Format("02/01/2006"),
		"CLT art. 477 §6º; trabalhista.md §4", true, true)
	k.criterio("trct", "Valores pagos no TRCT", "abatidos em linha negativa da mesma rubrica", "padrão do cálculo",
		true, true)
}
