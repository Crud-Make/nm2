package civel

import (
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// fator é o produto dos índices mês cheio, de mes(InicioCorrecao) a mes(ate) − 1, como as tabelas práticas.
// No regime legal o mês segue o regime do dia 1º: até ago./2024 com juros correndo não há correção à parte
// (a SELIC já corrige, Tema 1.368); antes dos juros, o índice escolhido; de set./2024 em diante, IPCA.
func (t *Tabela) fator(c *consulta, s Saldo, ate time.Time) *big.Rat {
	f := new(big.Rat).Set(ratUm)
	for m := mesDe(s.InicioCorrecao); m < mesDe(ate); m++ {
		if serie := t.serieDaCorrecao(s, m); serie != "" {
			f.Mul(f, fatorPct(c.valor(serie, m)))
		}
	}
	return f
}

func (t *Tabela) serieDaCorrecao(s Saldo, m mes) string {
	k := t.criterios
	switch {
	case k.Regime == RegimeTitulo:
		return serieDoIndice[k.CorrecaoTitulo]
	case m >= mesIPCA:
		return motor.SerieIPCA
	case !s.InicioJuros.IsZero() && m >= mesDe(s.InicioJuros):
		return ""
	}
	return serieDoIndice[k.CorrecaoAntes]
}

// juros soma as taxas do trecho, juros simples, pro rata por dias corridos (Res. CMN 5.171, art. 6º); a SELIC vale
// até 29/08/2024 e a taxa legal a partir de 30/08/2024, o que divide agosto/2024 em 29/31 e 2/31 (art. 8º, par. único).
func (t *Tabela) juros(c *consulta, tr intervalo) *big.Rat {
	k := t.criterios
	switch {
	case k.Regime == RegimeLegal || k.JurosTitulo == jurosLegal:
		pre, pos := tr.corte(vigenciaLei)
		return new(big.Rat).Add(c.somar(pre, c.daSerie(motor.SerieSELIC)), c.somar(pos, c.daSerie(motor.SerieTaxaLegal)))
	case k.JurosTitulo == jurosSELIC:
		return c.somar(tr, c.daSerie(motor.SerieSELIC))
	case k.JurosTitulo == jurosUmPorCento:
		return c.somar(tr, fixa(ratUm))
	}
	return c.somar(tr, fixa(k.JurosMensal))
}

// taxaDoMes devolve a taxa % do mês m.
type taxaDoMes func(m mes) *big.Rat

func fixa(v *big.Rat) taxaDoMes { return func(mes) *big.Rat { return v } }

// daSerie lê a taxa da série; a taxa legal já sai do BCB com piso 0 (CC 406 §3º) e o piso é mantido aqui.
func (c *consulta) daSerie(serie string) taxaDoMes {
	return func(m mes) *big.Rat {
		v := c.valor(serie, m)
		if v.Sign() < 0 && serie == motor.SerieTaxaLegal {
			return ratZero
		}
		return v
	}
}

// somar acumula taxa × dias usados / dias do mês em cada mês do trecho.
func (c *consulta) somar(tr intervalo, taxa taxaDoMes) *big.Rat {
	total := new(big.Rat)
	de, ate, ok := tr.meses()
	if !ok {
		return total
	}
	for m := de; m <= ate; m++ {
		r := tr.recorte(m)
		total.Add(total, proRata(taxa(m), dias(r.de, r.ate), m.dias()))
	}
	return total
}
