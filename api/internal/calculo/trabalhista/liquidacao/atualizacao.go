package liquidacao

import (
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// conta junta o que a atualização das parcelas usa.
type conta struct {
	s *series
	c verba.Contrato
	o Opcoes
}

// atualizada é a conta exata de uma parcela, antes do arredondamento.
type atualizada struct{ fator, corrigido, juros *big.Rat }

// atualizar aplica o regime do título ou o da SBDI-1 (trabalhista.md §5.3); juros simples, nunca sobre juros.
func (k *conta) atualizar(p verba.Parcela) atualizada {
	if k.o.Regime == RegimeTitulo {
		return k.peloTitulo(p)
	}
	v, a, d := p.Vencimento, k.c.Ajuizamento, k.c.DataCalculo
	fPre := k.fator(mesDe(v), min(mesDe(a), mesDe(d)), k.seriePreJudicial)
	base := vezes(p.Valor, fPre)
	juros := new(big.Rat)
	if p.Rubrica != rubricaDanoMoral {
		juros = pct(base, k.jurosPreJudiciais(intervalo{v, antes(a, d)}))
	}
	inicioJuros := depois(v, a)
	if p.Rubrica == rubricaDanoMoral {
		inicioJuros = a // Súm. 439: juros desde o ajuizamento, correção desde o arbitramento
	}
	selic, legal := intervalo{inicioJuros, d}.corte(vigenciaLei)
	juros.Add(juros, pct(base, k.somaTaxa(selic, k.daSerie(motor.SerieSELIC))))
	fPos := k.fator(max(mesDe(v), mesDe(a), mesIPCA), mesDe(d), func(mes) string { return motor.SerieIPCA })
	juros.Mul(juros, fPos) // os juros já vencidos seguem corrigidos pelo IPCA, sem render juros
	corrigido := vezes(base, fPos)
	juros.Add(juros, pct(corrigido, k.somaTaxa(legal, k.daSerie(motor.SerieTaxaLegal))))
	return atualizada{fator: vezes(fPre, fPos), corrigido: corrigido, juros: juros}
}

// seriePreJudicial: IPCA-E até ago./2024; depois, IPCA-E só na opção literal da SBDI-1 (§5.2).
func (k *conta) seriePreJudicial(m mes) string {
	if m < mesIPCA || k.o.PrePosLei == PreIPCAETR {
		return motor.SerieIPCAE
	}
	return motor.SerieIPCA
}

// jurosPreJudiciais soma a TR (Lei 8.177 art. 39 caput); na opção IPCA_TAXALEGAL a taxa legal substitui a TR desde
// 30/08/2024.
func (k *conta) jurosPreJudiciais(i intervalo) *big.Rat {
	if k.o.PrePosLei != PreIPCATaxaLegal {
		return k.somaTaxa(i, k.daSerie(motor.SerieTR))
	}
	pre, pos := i.corte(vigenciaLei)
	return soma(k.somaTaxa(pre, k.daSerie(motor.SerieTR)), k.somaTaxa(pos, k.daSerie(motor.SerieTaxaLegal)))
}

// peloTitulo: correção mês cheio do vencimento à data do cálculo e juros simples do ajuizamento (CLT art. 883).
func (k *conta) peloTitulo(p verba.Parcela) atualizada {
	t, v, d := k.o.Titulo, p.Vencimento, k.c.DataCalculo
	serie := serieDoIndice[t.Correcao]
	f := k.fator(mesDe(v), mesDe(d), func(mes) string { return serie })
	corrigido := vezes(p.Valor, f)
	inicio := depois(v, k.c.Ajuizamento)
	if p.Rubrica == rubricaDanoMoral {
		inicio = k.c.Ajuizamento
	}
	i := intervalo{inicio, d}
	var taxa *big.Rat
	switch t.Juros {
	case JurosSELIC:
		taxa = k.somaTaxa(i, k.daSerie(motor.SerieSELIC))
	case JurosLegal:
		pre, pos := i.corte(vigenciaLei)
		taxa = soma(k.somaTaxa(pre, k.daSerie(motor.SerieSELIC)), k.somaTaxa(pos, k.daSerie(motor.SerieTaxaLegal)))
	case JurosUm:
		taxa = k.somaTaxa(i, func(mes) *big.Rat { return ratUm })
	default:
		taxa = k.somaTaxa(i, func(mes) *big.Rat { return t.JurosMensal })
	}
	return atualizada{fator: f, corrigido: corrigido, juros: pct(corrigido, taxa)}
}

// fator é o produto dos índices mês cheio de de até ate − 1 (tabelas práticas); série vazia não corrige o mês.
func (k *conta) fator(de, ate mes, serie func(mes) string) *big.Rat {
	f := new(big.Rat).Set(ratUm)
	for m := de; m < ate; m++ {
		if n := serie(m); n != "" {
			f.Mul(f, fatorPct(k.s.valor(n, m)))
		}
	}
	return f
}

func (k *conta) daSerie(n string) func(mes) *big.Rat {
	return func(m mes) *big.Rat { return k.s.valor(n, m) }
}

// somaTaxa soma as taxas do trecho: pro rata pelos dias corridos do mês, ou mês cheio quando o trecho contém o dia 1º.
func (k *conta) somaTaxa(i intervalo, taxa func(mes) *big.Rat) *big.Rat {
	total := new(big.Rat)
	de, ate, ok := i.meses()
	if !ok {
		return total
	}
	for m := de; m <= ate; m++ {
		if k.o.ProRata == ProRataMesCheio {
			if contemDia(i, m.primeiroDia()) {
				total.Add(total, taxa(m))
			}
			continue
		}
		r := new(big.Rat).Mul(taxa(m), big.NewRat(int64(i.diasNoMes(m)), int64(m.dias())))
		total.Add(total, r)
	}
	return total
}

func contemDia(i intervalo, d time.Time) bool { return !d.Before(i.de) && d.Before(i.ate) }
