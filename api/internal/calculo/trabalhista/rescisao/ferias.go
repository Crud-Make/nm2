package rescisao

import (
	"fmt"
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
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
	base, prescritas, semInfo := new(big.Rat), new(big.Rat), 0
	var prescricao time.Time // do último período prescrito
	for _, a := range k.aquisitivos() {
		if a.fim.After(k.projetada) {
			base.Add(base, k.proporcionais(a))
			continue
		}
		if !a.informado {
			semInfo++
		}
		soma := base
		if k.c.QuinquenalVencida(k.prescricaoDe(a)) {
			soma, prescricao = prescritas, k.prescricaoDe(a)
		}
		soma.Add(soma, k.vencidas(a))
	}
	k.terco("1/3 constitucional sobre as férias", base, time.Time{})
	k.terco("1/3 constitucional sobre as férias prescritas", prescritas, prescricao)
	k.criterio("ferias", "Férias", "dias pelo art. 130; em dobro se o concessivo acabou antes da dispensa sem gozo; "+
		"proporcionais: 1/12 por mês do aquisitivo ou fração acima de 14 dias, até a data projetada", fonteFerias,
		true, false)
	if semInfo > 0 {
		k.criterio("ferias_nao_informadas", "Períodos de férias não informados",
			fmt.Sprintf("%d período(s) completo(s) tratados como não gozados e não pagos", semInfo), "padrão do cálculo",
			true, true)
	}
}

// terco lança o 1/3 das férias; o das prescritas vai à parte e prescreve com elas.
func (k *calculo) terco(descricao string, base *big.Rat, prescricao time.Time) {
	k.parcela(verba.Parcela{Rubrica: RubricaTercoFerias, Descricao: descricao, Competencia: competencia(k.c.Dispensa),
		Vencimento: k.vencimento, Prescricao: prescricao, Quantidade: "1/3", Valor: vezes(base, fracao(1, 3)),
		Fundamento: "CF art. 7º XVII"}, indenizatoria)
}

// prescricaoDe é de quando conta a prescrição das férias do período: do fim do concessivo ou, se acabou antes, do
// contrato (CLT art. 149).
func (k *calculo) prescricaoDe(a aquisitivo) time.Time {
	if c := a.concessivo(); c.Before(k.projetada) {
		return c
	}
	return k.projetada
}

// concessivo é o último dia dos 12 meses seguintes ao aquisitivo (CLT art. 134).
func (a aquisitivo) concessivo() time.Time { return maisMeses(a.inicio, 24).AddDate(0, 0, -1) }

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
	if !a.info.Gozadas && a.concessivo().Before(dia(k.c.Dispensa)) {
		v, qtd = vezes(v, rat(2)), qtd+" em dobro"
	}
	k.parcela(verba.Parcela{Rubrica: RubricaFeriasVencidas, Descricao: "Férias vencidas " + periodo(a),
		Competencia: competencia(k.c.Dispensa), Vencimento: k.vencimento, Prescricao: k.prescricaoDe(a), Quantidade: qtd,
		Valor: v, Fundamento: fonteFerias}, indenizatoria)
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
