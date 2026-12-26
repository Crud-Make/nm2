package liquidacao

import (
	"maps"
	"math/big"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// linha é a parcela em conta: os valores arredondados ao centavo e o que dela vai para INSS e IRRF.
type linha struct {
	p                       verba.Parcela
	fator                   *big.Rat
	corrigido, juros, total *big.Rat
	prescrita               bool
	motivo                  string
	inss, irrf              *big.Rat
}

func (l linha) fgts() bool { return strings.HasPrefix(l.p.Rubrica, prefixoRubricaFGT) }

func (l linha) salarial() bool { return l.p.Salarial && !l.prescrita && !l.fgts() }

// descontarINSS faz a memória mês a mês (Súm. 368 III) e rateia o desconto entre as parcelas da competência; se
// faltar a tabela conferida de alguma competência, recusa todo o desconto e devolve o aviso.
func descontarINSS(c verba.Contrato, ls []linha) ([]INSSDaCompetencia, string) {
	grupos := map[string][]int{}
	for i, l := range ls {
		if l.salarial() {
			grupos[l.p.Competencia] = append(grupos[l.p.Competencia], i)
		}
	}
	var faltam []string
	var out []INSSDaCompetencia
	for _, comp := range slices.Sorted(maps.Keys(grupos)) {
		t, ok := inssDa(comp)
		if !ok {
			faltam = append(faltam, comp)
			continue
		}
		out = append(out, inssDaCompetencia(c, comp, t, ls, grupos[comp]))
	}
	if len(faltam) > 0 {
		for i := range ls {
			ls[i].inss = new(big.Rat)
		}
		return nil, "INSS do empregado não descontado: falta a tabela conferida das competências " + strings.Join(faltam, ", ") +
			"; o desconto não é estimado (spec 094, cenário 28)"
	}
	return out, ""
}

func inssDaCompetencia(c verba.Contrato, comp string, t tabelaINSS, ls []linha, idx []int) INSSDaCompetencia {
	deferido, total := new(big.Rat), new(big.Rat)
	for _, i := range idx {
		deferido.Add(deferido, ls[i].p.Valor)
		total.Add(total, ls[i].total)
	}
	jaPago := new(big.Rat)
	if !strings.HasSuffix(comp, "-13") {
		jaPago = salarioDe(c, comp)
	}
	base := soma(deferido, jaPago)
	if base.Cmp(t.teto()) > 0 {
		base = t.teto()
	}
	devido, retido := t.progressivo(base), t.progressivo(jaPago)
	desconto := centavos(menos(devido, retido))
	atualizado := desconto
	if deferido.Sign() != 0 {
		atualizado = centavos(new(big.Rat).Quo(vezes(desconto, total), deferido))
	}
	ratear(ls, idx, atualizado, func(l linha) *big.Rat { return l.p.Valor }, func(l *linha, v *big.Rat) { l.inss = v })
	return INSSDaCompetencia{Competencia: comp, Deferido: deferido, JaPago: jaPago, Base: base, Devido: centavos(devido),
		JaRetido: centavos(retido), Desconto: desconto, Atualizado: atualizado, Tabela: t.fonte}
}

// salarioDe é o salário já pago na competência; o mês sem valor usa o último anterior (verba.Contrato).
func salarioDe(c verba.Contrato, comp string) *big.Rat {
	melhor := ""
	for k := range c.Salarios {
		if k <= comp && k > melhor {
			melhor = k
		}
	}
	if melhor == "" {
		return new(big.Rat)
	}
	return c.Salarios[melhor]
}

// ratear divide o valor entre as linhas pelo peso, ao centavo; a última leva a diferença para a soma fechar.
func ratear(ls []linha, idx []int, valor *big.Rat, peso func(linha) *big.Rat, gravar func(*linha, *big.Rat)) {
	pesoTotal := new(big.Rat)
	for _, i := range idx {
		pesoTotal.Add(pesoTotal, peso(ls[i]))
	}
	resto := new(big.Rat).Set(valor)
	for n, i := range idx {
		parte := resto
		if n < len(idx)-1 && pesoTotal.Sign() != 0 {
			parte = centavos(new(big.Rat).Quo(vezes(valor, peso(ls[i])), pesoTotal))
		}
		gravar(&ls[i], parte)
		resto = menos(resto, parte)
	}
}
