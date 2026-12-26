package execucao

import (
	"math/big"
	"time"
)

// escolha é a versão aplicada inteira a uma condenação (Tema 1.354 STJ, sem combinar leis).
type escolha struct {
	versao   versao
	regra    regra
	testadas []string
	titulo   bool
}

// vigentes são as versões entre a data do fato e hoje: a do fato e as posteriores já publicadas.
func vigentes(fato, hoje time.Time) []versao {
	var out []versao
	for _, v := range versoes {
		if v.de.After(hoje) || (!v.ate.IsZero() && v.ate.Before(fato)) {
			continue
		}
		out = append(out, v)
	}
	return out
}

// maisBenefica testa cada versão vigente e fica com o menor percentual; no empate, a que não veda o livramento.
func maisBenefica(c condenacao, hoje time.Time) escolha {
	var e escolha
	for _, v := range vigentes(c.fato, hoje) {
		r := v.regra(c.perfil)
		e.testadas = append(e.testadas, v.chave+" "+r.texto)
		if e.regra.pct == nil || melhor(r, e.regra) {
			e.versao, e.regra = v, r
		}
	}
	if c.pctTitulo != nil {
		e.regra = regra{pct: new(big.Rat).Quo(c.pctTitulo, big.NewRat(100, 1)), texto: c.pctTitulo.FloatString(2) + "%",
			inciso: "percentual fixado na decisão (por força do título)", vedaLC: e.regra.vedaLC}
		e.titulo = true
	}
	return e
}

func melhor(r, atual regra) bool {
	if c := r.pct.Cmp(atual.pct); c != 0 {
		return c < 0
	}
	return !r.vedaLC && atual.vedaLC
}

// fracaoLivramento é a de CP art. 83 (I, II e V) por condenação; ok falso quando o livramento é vedado.
func fracaoLivramento(c condenacao, e escolha, p pedido) (*big.Rat, string, bool) {
	switch {
	case e.regra.vedaLC:
		return nil, "vedado (" + e.regra.inciso + ")", false
	case c.lei15358:
		return nil, "vedado (Lei 15.358/2026, art. 2º, §4º, III)", false
	case c.perfil.hediondoAmplo() && c.perfil.especifico():
		return nil, "vedado (CP art. 83, V: reincidente específico)", false
	case c.perfil.hediondoAmplo():
		return big.NewRat(2, 3), "mais de 2/3 (CP art. 83, V)", true
	case !c.perfil.primario():
		return big.NewRat(1, 2), "mais de 1/2 (CP art. 83, II)", true
	case p.mausAntecedentes && p.fracaoMaus == fracaoMetade:
		return big.NewRat(1, 2), "mais de 1/2 (primário com maus antecedentes)", true
	case p.mausAntecedentes:
		return big.NewRat(1, 3), "mais de 1/3 (primário com maus antecedentes, escolha do advogado)", true
	}
	return big.NewRat(1, 3), "mais de 1/3 (CP art. 83, I)", true
}
