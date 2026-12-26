package rescisao

import (
	"fmt"
	"math/big"
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// saldo lança o saldo de salário do mês da dispensa, mês comercial de 30 dias (trabalhista.md §2.2 B).
func (k *calculo) saldo() {
	inicio := time.Date(k.c.Dispensa.Year(), k.c.Dispensa.Month(), 1, 0, 0, 0, 0, time.UTC)
	if dia(k.c.Admissao).After(inicio) {
		inicio = dia(k.c.Admissao)
	}
	dias := min(diasEntre(inicio, k.c.Dispensa), 30)
	k.rescisoria(RubricaSaldoSalario, "Saldo de salário", strconv.Itoa(dias)+" dias", porDia(k.salario, dias),
		salarialPlena, "CLT arts. 459 e 477")
	k.criterio("saldo_salario", "Saldo de salário", "salário ÷ 30 × dias do mês da dispensa (no máximo 30)",
		"CLT art. 64 parágrafo único; prática PJe-Calc", true, false)
}

// decimo lança o 13º proporcional de cada ano tocado pela rescisão, até a data projetada (§2.2 C).
func (k *calculo) decimo() {
	if !k.r.decimo {
		k.criterio("decimo_terceiro", "13º proporcional", "não devido nesta modalidade", k.r.fundamento, true, false)
		return
	}
	for ano := k.c.Dispensa.Year(); ano <= k.projetada.Year(); ano++ {
		avos := k.avosDoDecimo(ano)
		p := k.decimoDoAno(ano, avos)
		k.parcela(p, salarialPlena)
		k.adiantamentoDoDecimo(ano, p)
	}
	k.criterio("decimo_terceiro", "13º proporcional", "1/12 por mês civil com 15 dias ou mais, até a data projetada",
		"Lei 4.090/1962 art. 1º §2º e art. 3º", true, false)
}

// decimoDoAno é a parcela do 13º proporcional de um ano.
func (k *calculo) decimoDoAno(ano, avos int) verba.Parcela {
	f := k.r.fatorDasProporcionais()
	qtd := fmt.Sprintf("%d/12", avos)
	if f.Cmp(rat(1)) != 0 {
		qtd += " × " + f.RatString()
	}
	return verba.Parcela{Rubrica: RubricaDecimoTerceiro, Descricao: fmt.Sprintf("13º salário proporcional de %d", ano),
		Competencia: fmt.Sprintf("%d-13", ano), Vencimento: k.vencimento, Quantidade: qtd,
		Valor: vezes(k.salario, fracao(int64(avos), 12), f), Fundamento: "Lei 4.090/1962 art. 3º; " + k.r.fundamento}
}

// adiantamentoDoDecimo abate, em linha negativa, o 13º já pago no ano.
func (k *calculo) adiantamentoDoDecimo(ano int, p verba.Parcela) {
	for _, d := range k.e.DecimosPagos {
		if d.Ano != ano || d.Valor.Sign() == 0 {
			continue
		}
		p.Descricao, p.Quantidade = fmt.Sprintf("13º de %d já pago", ano), ""
		p.Valor = new(big.Rat).Neg(d.Valor)
		k.parcela(p, salarialPlena)
	}
}

// avosDoDecimo conta os meses civis do ano com 15 dias ou mais de contrato até a data projetada.
func (k *calculo) avosDoDecimo(ano int) int {
	avos := 0
	for m := time.January; m <= time.December; m++ {
		inicio := time.Date(ano, m, 1, 0, 0, 0, 0, time.UTC)
		fim := inicio.AddDate(0, 1, -1)
		if dia(k.c.Admissao).After(inicio) {
			inicio = dia(k.c.Admissao)
		}
		if k.projetada.Before(fim) {
			fim = k.projetada
		}
		if diasEntre(inicio, fim) >= 15 {
			avos++
		}
	}
	return avos
}
