package rescisao

import (
	"fmt"
	"math/big"
	"time"
)

const fonteFerias = "CLT arts. 130, 137, 146 e 147; CF art. 7º XVII"

// aquisitivo é um período aquisitivo do contrato, com o que foi informado dele.
type aquisitivo struct {
	inicio, fim time.Time
	info        PeriodoDeFerias
	informado   bool
}

// ferias lança as vencidas (simples ou em dobro), as proporcionais e o 1/3 (trabalhista.md §2.2 D).
func (k *calculo) ferias() {
	base, semInfo := new(big.Rat), 0
	for _, a := range k.aquisitivos() {
		var v *big.Rat
		if a.fim.After(k.projetada) {
			v = k.proporcionais(a)
		} else {
			v = k.vencidas(a)
			if !a.informado {
				semInfo++
			}
		}
		base.Add(base, v)
	}
	k.rescisoria(RubricaTercoFerias, "1/3 constitucional sobre as férias", "1/3", vezes(base, fracao(1, 3)),
		indenizatoria, "CF art. 7º XVII")
	k.criterio("ferias", "Férias", "dias pelo art. 130; em dobro se o concessivo acabou antes da dispensa sem gozo; "+
		"proporcionais: 1/12 por mês do aquisitivo ou fração acima de 14 dias, até a data projetada", fonteFerias,
		true, false)
	if semInfo > 0 {
		k.criterio("ferias_nao_informadas", "Períodos de férias não informados",
			fmt.Sprintf("%d período(s) completo(s) tratados como não gozados e não pagos", semInfo), "padrão do cálculo",
			true, true)
	}
}

// aquisitivos lista os períodos do contrato até a data projetada.
func (k *calculo) aquisitivos() []aquisitivo {
	var out []aquisitivo
	adm := dia(k.c.Admissao)
	for n := 0; !maisMeses(adm, 12*n).After(k.projetada); n++ {
		a := aquisitivo{inicio: maisMeses(adm, 12*n), fim: maisMeses(adm, 12*(n+1)).AddDate(0, 0, -1)}
		for _, p := range k.e.Ferias {
			if dia(p.Inicio).Equal(a.inicio) {
				a.info, a.informado = p, true
			}
		}
		out = append(out, a)
	}
	return out
}

// vencidas lança as férias de um período completo não pago e devolve o valor (base do 1/3).
func (k *calculo) vencidas(a aquisitivo) *big.Rat {
	if a.info.Pagas {
		return new(big.Rat)
	}
	dias := diasDeDireito(a.info.Faltas)
	v, qtd := porDia(k.salario, dias), fmt.Sprintf("%d dias", dias)
	concessivo := maisMeses(a.inicio, 24).AddDate(0, 0, -1)
	if !a.info.Gozadas && concessivo.Before(dia(k.c.Dispensa)) {
		v, qtd = vezes(v, rat(2)), qtd+" em dobro"
	}
	k.rescisoria(RubricaFeriasVencidas, "Férias vencidas "+periodo(a), qtd, v, indenizatoria, fonteFerias)
	return v
}

// proporcionais lança as férias do período em curso e devolve o valor (base do 1/3).
func (k *calculo) proporcionais(a aquisitivo) *big.Rat {
	if !k.r.proporcionais {
		return new(big.Rat)
	}
	avos, dias, f := avosDeFerias(a.inicio, k.projetada), diasDeDireito(a.info.Faltas), k.r.fatorDasProporcionais()
	v := vezes(k.salario, fracao(int64(avos), 12), fracao(int64(dias), 30), f)
	qtd := fmt.Sprintf("%d/12", avos)
	if dias != 30 {
		qtd += fmt.Sprintf(" de %d dias", dias)
	}
	if f.Cmp(rat(1)) != 0 {
		qtd += " × " + f.RatString()
	}
	k.rescisoria(RubricaFeriasProporcionais, "Férias proporcionais "+periodo(a), qtd, v, indenizatoria,
		"CLT art. 146 parágrafo único e art. 147; Súmula 261 TST")
	return v
}

// avosDeFerias conta os meses do aquisitivo até fim, mais 1 se a fração passa de 14 dias (CLT art. 146 p.ú.).
func avosDeFerias(inicio, fim time.Time) int {
	meses := 0
	for meses < 12 && !maisMeses(inicio, meses+1).AddDate(0, 0, -1).After(fim) {
		meses++
	}
	if meses < 12 && diasEntre(maisMeses(inicio, meses), fim) > 14 {
		meses++
	}
	return meses
}

// diasDeDireito são os dias de férias pelas faltas injustificadas do aquisitivo (CLT art. 130).
func diasDeDireito(faltas int) int {
	switch {
	case faltas <= 5:
		return 30
	case faltas <= 14:
		return 24
	case faltas <= 23:
		return 18
	case faltas <= 32:
		return 12
	}
	return 0
}

// periodo escreve o aquisitivo para a descrição.
func periodo(a aquisitivo) string {
	return fmt.Sprintf("%d/%d (%s a %s)", a.inicio.Year(), a.fim.Year(), a.inicio.Format("02/01/2006"),
		a.fim.Format("02/01/2006"))
}
