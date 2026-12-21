package jornada

import (
	"math/big"
	"time"
)

// regraNoturna é o horário e o adicional noturno (CLT 73; Lei 5.889/73 art. 7º).
type regraNoturna struct {
	nome     string
	pct      *big.Rat
	reduzida bool // hora de 52'30" (só urbano)
	ini, fim int  // minutos do dia; fim no dia seguinte
	fonte    string
}

var regrasNoturnas = map[string]regraNoturna{
	NoturnoUrbano:  {NoturnoUrbano, rat(20), true, 22 * 60, 29 * 60, "CLT art. 73 caput e §§ 1º e 2º"},
	NoturnoLavoura: {NoturnoLavoura, rat(25), false, 21 * 60, 29 * 60, "Lei 5.889/73 art. 7º (lavoura)"},
	NoturnoPecuar:  {NoturnoPecuar, rat(25), false, 20 * 60, 28 * 60, "Lei 5.889/73 art. 7º (pecuária)"},
}

func (p *pedido) validarNoturno() error {
	nome := p.e.Noturno
	if nome == "" {
		nome = NoturnoUrbano
		if p.c.Categoria == "rural" {
			nome = NoturnoLavoura
		}
	}
	r, ok := regrasNoturnas[nome]
	if !ok {
		return campo("noturno", "use urbano, lavoura ou pecuaria")
	}
	p.noturno = r
	return nil
}

// fictas converte horas-relógio noturnas em horas fictas (60/52,5 = 8/7 no urbano).
func (p *pedido) fictas(q *big.Rat) *big.Rat {
	if q == nil {
		return new(big.Rat)
	}
	if p.noturno.reduzida {
		return mul(q, fracao(8, 7))
	}
	return new(big.Rat).Set(q)
}

// divisorPadrao é o divisor da jornada e da categoria (trabalhista.md §3.1).
func divisorPadrao(categoria string, semanal int) (int64, string, bool) {
	switch categoria {
	case "bancario_6h":
		return 180, "Súmula 124 I \"a\" TST", true
	case "bancario_8h":
		return 220, "Súmula 124 I \"b\" TST", true
	}
	switch semanal {
	case 44:
		return 220, "praxe para 44 h (CF art. 7º XIII); a Súm. 431 trata só das 40 h", true
	case 40:
		return 200, "Súmula 431 TST (IRR 260)", true
	case 36:
		return 180, "praxe para 36 h (36 × 5)", true
	case 30:
		return 150, "praxe para 30 h (30 × 5)", true
	}
	return 0, "", false
}

func (p *pedido) validarDivisor() error {
	switch p.c.Categoria {
	case "", "comum", "bancario_6h", "bancario_8h", "rural", "domestico":
	default:
		return campo("categoria", "use comum, bancario_6h, bancario_8h, rural ou domestico")
	}
	d, fonte, ok := divisorPadrao(p.c.Categoria, p.c.JornadaSemanal)
	if p.e.Divisor < 0 || p.e.Divisor > 400 {
		return campo("divisor", "entre 1 e 400")
	}
	if p.e.Divisor > 0 {
		p.divisor = int64(p.e.Divisor)
		p.criterio("jornada.divisor", "Divisor da hora", itoa64(p.divisor)+" (informado)", "trabalhista.md §8 item 8", false)
		return nil
	}
	if !ok {
		return campo("jornadaSemanal", "use 44, 40, 36 ou 30 horas, ou informe o divisor")
	}
	p.divisor = d
	p.criterio("jornada.divisor", "Divisor da hora", itoa64(d), fonte, true)
	return nil
}

// fracaoDoMes é a parte do mês dentro de [de, ate], em trinta avos (mês cheio = 1).
func fracaoDoMes(m mes, de, ate time.Time) *big.Rat {
	a, b := m.inicio(), m.fim()
	if de.After(a) {
		a = de
	}
	if ate.Before(b) {
		b = ate
	}
	if b.Before(a) {
		return new(big.Rat)
	}
	if a.Equal(m.inicio()) && b.Equal(m.fim()) {
		return rat(1)
	}
	dias := int64(b.Sub(a).Hours()/24) + 1
	if dias > 30 {
		dias = 30
	}
	return fracao(dias, 30)
}

// valorAdicional é o adicional do mês cheio (antes da fração), ou zero fora do período.
func (p *pedido) valorAdicional(a *adicional, m mes) *big.Rat {
	if a == nil || mesDe(a.ate) < m || mesDe(a.de) > m {
		return new(big.Rat)
	}
	base := p.salario(m)
	if a.sobreSM {
		base = p.e.SalarioMinimo[m.String()]
	}
	return mul(base, a.pct, fracao(1, 100))
}

// hora é o valor-hora da competência: salário + habituais (Súm. 264) + insalubridade (Súm. 139) e
// periculosidade (Súm. 132), sobre o divisor.
func (p *pedido) hora(m mes) *big.Rat {
	base := soma(p.salario(m), p.habituais[m], p.valorAdicional(p.insal, m), p.valorAdicional(p.peric, m))
	return div(base, rat(p.divisor))
}
