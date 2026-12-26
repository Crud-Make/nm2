package liquidacao

import (
	"math/big"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// tributavel diz se a parcela entra no IRRF; FGTS nunca entra.
func (l linha) tributavel() bool { return l.p.Tributavel && !l.prescrita && !l.fgts() }

func (l linha) decimo() bool { return strings.HasSuffix(l.p.Competencia, "-13") }

// grupoIR separa as contas: anos anteriores no RRA (art. 12-A caput, red. Lei 13.149/2015), ano do pagamento na
// tabela mensal; o 13º sempre à parte (Lei 7.713 art. 26).
type grupoIR struct {
	rotulo           string
	anterior, decimo bool
}

var gruposIR = []grupoIR{
	{"RRA, anos anteriores", true, false},
	{"RRA do 13º, anos anteriores", true, true},
	{"tabela mensal, ano do pagamento", false, false},
	{"13º do ano do pagamento", false, true},
}

// descontarIRRF usa a tabela do mês do pagamento (a data do cálculo): base sem juros (OJ 400), menos INSS, dependentes e
// honorários contratuais proporcionais. Sem tabela conferida para alguma conta, recusa todo o IRRF e avisa.
func descontarIRRF(c verba.Contrato, ls []linha, o Opcoes, bruto *big.Rat) ([]IRRFDoRRA, string) {
	pagamento := mesDe(c.DataCalculo).String()
	t, ok := irrfDe(pagamento)
	if !ok {
		return nil, "IRRF não descontado: falta a tabela conferida do IR para o pagamento em " + pagamento +
			"; o imposto não é estimado (spec 094, cenário 28)"
	}
	var out []IRRFDoRRA
	var rateios [][]int
	for _, g := range gruposIR {
		idx := doGrupo(ls, g, pagamento[:4])
		if len(idx) == 0 {
			continue
		}
		if t.redutor && (g.anterior || g.decimo) {
			return nil, "IRRF não descontado: a redução da Lei 15.270/2025 no " + g.rotulo + " ainda está em conferência " +
				"(a lei não diz como aplicá-la; IN RFB pendente); o imposto não é estimado"
		}
		r := contaIR(ls, idx, t, o, bruto, g)
		out, rateios = append(out, r), append(rateios, idx)
	}
	for i, r := range out {
		ratear(ls, rateios[i], r.Imposto, func(l linha) *big.Rat { return l.corrigido }, func(l *linha, v *big.Rat) { l.irrf = v })
	}
	return out, ""
}

func doGrupo(ls []linha, g grupoIR, anoPagamento string) []int {
	var idx []int
	for i, l := range ls {
		if l.tributavel() && l.decimo() == g.decimo && (l.p.Competencia[:4] < anoPagamento) == g.anterior {
			idx = append(idx, i)
		}
	}
	return idx
}

func contaIR(ls []linha, idx []int, t tabelaIRRF, o Opcoes, bruto *big.Rat, g grupoIR) IRRFDoRRA {
	r := IRRFDoRRA{Rotulo: g.rotulo, Tributavel: new(big.Rat), INSS: new(big.Rat), Honorarios: new(big.Rat),
		Dependentes: new(big.Rat), Reducao: new(big.Rat), Tabela: t.fonte, Meses: 1}
	competencias := map[string]bool{}
	for _, i := range idx {
		r.Tributavel.Add(r.Tributavel, ls[i].corrigido)
		r.INSS.Add(r.INSS, ls[i].inss)
		competencias[ls[i].p.Competencia] = true
	}
	if g.anterior {
		r.Meses = len(competencias)
	}
	if o.HonorariosContratuais != nil && bruto.Sign() > 0 {
		// art. 12-A §2º: a despesa com o advogado sai na proporção dos rendimentos tributáveis no total recebido
		r.Honorarios = centavos(new(big.Rat).Quo(vezes(o.HonorariosContratuais, r.Tributavel), bruto))
	}
	r.Dependentes = vezes(t.dependente, big.NewRat(int64(o.Dependentes*r.Meses), 1))
	r.Base = menos(menos(menos(r.Tributavel, r.INSS), r.Honorarios), r.Dependentes)
	if r.Base.Sign() < 0 {
		r.Base = new(big.Rat)
	}
	imposto := t.imposto(r.Base, r.Meses)
	if t.redutor {
		r.Reducao = centavos(reducao(imposto, r.Tributavel))
	}
	r.Imposto = centavos(menos(imposto, r.Reducao))
	return r
}

// reducao é a do art. 3º-A da Lei 9.250 (Lei 15.270/2025), sobre os rendimentos tributáveis do mês, depois da tabela.
func reducao(imposto, renda *big.Rat) *big.Rat {
	r := new(big.Rat)
	switch {
	case renda.Cmp(rat("5000")) <= 0:
		r = rat("312.89")
	case renda.Cmp(rat("7350")) <= 0:
		r = menos(rat("978.62"), vezes(rat("0.133145"), renda))
	}
	if r.Cmp(imposto) > 0 {
		return new(big.Rat).Set(imposto)
	}
	return r
}
