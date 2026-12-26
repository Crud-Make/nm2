package rescisao

import (
	"fmt"
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

const fonteFGTS = "Lei 8.036/1990 arts. 15 e 18; Súmula 305 TST; OJ 195 SDI-1"

// fgtsRescisorio lança 8% sobre as parcelas que incidem FGTS, já líquidas do TRCT (trabalhista.md §2.2 E).
func (k *calculo) fgtsRescisorio() *big.Rat {
	base := new(big.Rat)
	for _, p := range k.parcelas {
		if p.IncideFGTS {
			base.Add(base, p.Valor)
		}
	}
	v := new(big.Rat)
	if base.Sign() > 0 {
		v = centavos(vezes(base, fracao(8, 100)))
	}
	k.rescisoria(RubricaFGTSRescisorio, "FGTS sobre as rescisórias", "8%", v, indenizatoria, fonteFGTS)
	k.criterio("fgts_rescisorio", "FGTS das rescisórias", "8% sobre saldo, 13º e aviso indenizado; não sobre férias "+
		"indenizadas e 1/3", fonteFGTS, true, false)
	return v
}

// multaFGTS lança a multa (40% ou 20%) sobre os depósitos do contrato mais o FGTS das rescisórias.
func (k *calculo) multaFGTS(devidoNoContrato, rescisorio *big.Rat) {
	switch {
	case k.r.multaFGTS == 0:
		k.criterio("multa_fgts", "Multa do FGTS", "não devida nesta modalidade", k.r.fundamento, true, false)
		return
	case k.e.FGTSDepositado == nil:
		k.criterio("multa_fgts", "Multa do FGTS", "não calculada: total depositado não informado", fonteFGTS, true, true)
		return
	}
	base := new(big.Rat).Set(k.e.FGTSDepositado)
	if devidoNoContrato.Cmp(base) > 0 {
		base.Set(devidoNoContrato)
	}
	base.Add(base, rescisorio)
	pct := fmt.Sprintf("%d%%", k.r.multaFGTS)
	k.rescisoria(RubricaMultaFGTS, "Multa sobre o FGTS", pct, vezes(base, fracao(k.r.multaFGTS, 100)), indenizatoria,
		"Lei 8.036/1990 art. 18 §§1º e 2º; "+k.r.fundamento)
	k.criterio("multa_fgts", "Multa do FGTS", pct+" sobre os depósitos do contrato (o maior entre o depositado e o "+
		"devido) mais o FGTS das rescisórias, valores nominais", "Lei 8.036/1990 art. 18 §§1º e 2º", true, true)
}

// diferencasFGTS lança, por competência, os 8% devidos no contrato que o depositado não cobre (imputado do mais
// antigo); devolve o total devido no contrato.
func (k *calculo) diferencasFGTS() *big.Rat {
	devido := new(big.Rat)
	if !k.e.DiferencasFGTS {
		return devido
	}
	resta := new(big.Rat).Set(k.e.FGTSDepositado)
	for _, p := range k.depositosDevidos() {
		devido.Add(devido, p.Valor)
		abate := new(big.Rat).Set(p.Valor)
		if resta.Cmp(abate) < 0 {
			abate.Set(resta)
		}
		resta.Sub(resta, abate)
		p.Valor = new(big.Rat).Sub(p.Valor, abate)
		k.parcela(p, indenizatoria)
	}
	k.criterio("diferencas_fgts", "Diferenças de FGTS", "8% sobre o salário de cada mês até o anterior ao da "+
		"dispensa e sobre o 13º dos anos anteriores, menos o depositado, imputado do mês mais antigo; vencimento "+
		"no dia 20 do mês seguinte", "Lei 8.036/1990 art. 15; OJ 302 SDI-1", true, false)
	return devido
}

// depositosDevidos são os 8% de cada competência do contrato antes do mês da dispensa, com os 13º dos anos fechados.
func (k *calculo) depositosDevidos() []verba.Parcela {
	var out []verba.Parcela
	adm, ultimo := dia(k.c.Admissao), time.Date(k.c.Dispensa.Year(), k.c.Dispensa.Month(), 1, 0, 0, 0, 0, time.UTC)
	for m := time.Date(adm.Year(), adm.Month(), 1, 0, 0, 0, 0, time.UTC); m.Before(ultimo); m = m.AddDate(0, 1, 0) {
		dias := 30
		if m.Before(adm) {
			dias = min(diasEntre(adm, m.AddDate(0, 1, -1)), 30)
		}
		out = append(out, k.deposito(competencia(m), m.AddDate(0, 1, 19), porDia(salarioEm(k.c, m), dias)))
		if m.Month() == time.December {
			avos := avosDoAnoFechado(adm, m.Year())
			out = append(out, k.deposito(fmt.Sprintf("%d-13", m.Year()), m.AddDate(0, 1, 19),
				vezes(salarioEm(k.c, m), fracao(int64(avos), 12))))
		}
	}
	return out
}

// deposito é a parcela de 8% sobre a remuneração de uma competência.
func (k *calculo) deposito(comp string, vencimento time.Time, remuneracao *big.Rat) verba.Parcela {
	return verba.Parcela{Rubrica: RubricaDiferencasFGTS, Descricao: "Diferença de FGTS de " + comp, Competencia: comp,
		Vencimento: vencimento, Quantidade: "8%", Valor: centavos(vezes(remuneracao, fracao(8, 100))),
		Fundamento: "Lei 8.036/1990 art. 15; OJ 302 SDI-1"}
}

// avosDoAnoFechado são os avos do 13º de um ano inteiro do contrato (mês civil com 15 dias ou mais).
func avosDoAnoFechado(adm time.Time, ano int) int {
	if adm.Year() < ano {
		return 12
	}
	avos := 12 - int(adm.Month())
	if diasEntre(adm, time.Date(ano, adm.Month()+1, 0, 0, 0, 0, 0, time.UTC)) >= 15 {
		avos++
	}
	return avos
}
