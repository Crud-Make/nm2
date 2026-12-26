package jornada

import (
	"math/big"
	"sort"
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// limiteCompetencias é o teto do cenário 42 (50 anos).
const limiteCompetencias = 600

// pedido é a Entrada validada, pronta para calcular.
type pedido struct {
	c            verba.Contrato
	e            Entrada
	de, ate      time.Time
	cal          calendario
	p50, p100    *big.Rat
	divisor      int64
	noturno      regraNoturna
	salarioMeses []mes
	salarios     map[mes]*big.Rat
	habituais    map[mes]*big.Rat
	insal, peric *adicional
	meses        []mesApurado
	reflexoDSR   string
	criterios    []motor.Criterio
}

// mesApurado são as quantidades de uma competência, já no recorte do período.
type mesApurado struct {
	m                       mes
	de, ate                 time.Time
	q50, q100, qNot, qHENot *big.Rat // horas-relógio
	uteis, repousos         int
	intervaloMin, diasTrab  int
	marca                   bool // já veio na lista
}

// adicional é a insalubridade ou a periculosidade no período.
type adicional struct {
	de, ate time.Time
	pct     *big.Rat
	sobreSM bool // base salário mínimo (senão salário-base)
	rubrica string
	rotulo  string
	fonte   string
}

func campo(chave, motivo string) error { return &motor.ErroDeCampo{Campo: chave, Motivo: motivo} }

// novoPedido valida a Entrada contra o contrato.
func novoPedido(c verba.Contrato, e Entrada) (*pedido, error) {
	p := &pedido{c: c, e: e}
	passos := []func() error{p.validarPeriodo, p.validarPercentuais, p.validarDivisor, p.validarNoturno,
		p.validarSalarios, p.validarHabituais, p.validarAdicionais, p.validarReflexoDSR, p.montarMeses}
	for _, passo := range passos {
		if err := passo(); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func (p *pedido) validarPeriodo() error {
	if p.c.Admissao.IsZero() || p.c.Dispensa.Before(p.c.Admissao) {
		return campo("inicio", "contrato sem admissão ou com dispensa antes dela")
	}
	p.de, p.ate = dia(p.c.Admissao), dia(p.c.Dispensa)
	if !p.e.Inicio.IsZero() {
		if dia(p.e.Inicio).Before(p.de) || dia(p.e.Inicio).After(p.ate) {
			return campo("inicio", "fora do contrato")
		}
		p.de = dia(p.e.Inicio)
	}
	if !p.e.Fim.IsZero() {
		if dia(p.e.Fim).Before(p.de) || dia(p.e.Fim).After(p.ate) {
			return campo("fim", "antes do início ou depois da dispensa")
		}
		p.ate = dia(p.e.Fim)
	}
	if int(mesDe(p.ate)-mesDe(p.de))+1 > limiteCompetencias {
		return campo("periodo", "acima de 600 competências (50 anos)")
	}
	for i, f := range p.e.FeriadosLocais {
		if f.IsZero() {
			return campo("feriadosLocais["+strconv.Itoa(i)+"]", "data vazia")
		}
	}
	p.cal = novoCalendario(p.e.FeriadosLocais, mesDe(p.de), mesDe(p.ate)+1)
	return nil
}

func (p *pedido) validarPercentuais() error {
	p.p50, p.p100 = rat(50), rat(100)
	if p.e.PercentualHE50 != nil {
		if p.e.PercentualHE50.Cmp(rat(50)) < 0 || p.e.PercentualHE50.Cmp(rat(400)) > 0 {
			return campo("percentualHE50", "entre 50 (CF 7º XVI) e 400")
		}
		p.p50 = p.e.PercentualHE50
	}
	if p.e.PercentualHE100 != nil {
		if p.e.PercentualHE100.Cmp(rat(50)) < 0 || p.e.PercentualHE100.Cmp(rat(400)) > 0 {
			return campo("percentualHE100", "entre 50 e 400")
		}
		p.p100 = p.e.PercentualHE100
	}
	return nil
}

func (p *pedido) validarSalarios() error {
	p.salarios = map[mes]*big.Rat{}
	for k, v := range p.c.Salarios {
		m, ok := lerMes(k)
		if !ok || v == nil || v.Sign() < 0 {
			return campo("salarios", "competência "+k+" inválida ou valor negativo")
		}
		p.salarios[m] = v
		p.salarioMeses = append(p.salarioMeses, m)
	}
	sort.Slice(p.salarioMeses, func(i, j int) bool { return p.salarioMeses[i] < p.salarioMeses[j] })
	if len(p.salarioMeses) == 0 || p.salarioMeses[0] > mesDe(p.de) {
		return campo("salarios", "sem salário no início do período ("+mesDe(p.de).String()+")")
	}
	return nil
}

// salario é o salário-base da competência ou o último anterior.
func (p *pedido) salario(m mes) *big.Rat {
	i := sort.Search(len(p.salarioMeses), func(i int) bool { return p.salarioMeses[i] > m })
	return p.salarios[p.salarioMeses[i-1]]
}

func (p *pedido) validarHabituais() error {
	p.habituais = map[mes]*big.Rat{}
	for i, h := range p.e.ParcelasHabituais {
		m, ok := lerMes(h.Competencia)
		if !ok {
			return campo("parcelasHabituais["+strconv.Itoa(i)+"].competencia", "use aaaa-mm")
		}
		if h.Valor == nil || h.Valor.Sign() < 0 {
			return campo("parcelasHabituais["+strconv.Itoa(i)+"].valor", "valor vazio ou negativo")
		}
		p.habituais[m] = soma(p.habituais[m], h.Valor)
	}
	return nil
}

func (p *pedido) validarReflexoDSR() error {
	switch p.e.ReflexoDSR {
	case "":
		p.reflexoDSR = ReflexoDSRDesde2023
	case ReflexoDSRDesde2023, ReflexoDSRNunca, ReflexoDSRSempre:
		p.reflexoDSR = p.e.ReflexoDSR
	default:
		return campo("reflexoDSR", "use a_partir_20_03_2023, nunca ou sempre")
	}
	return nil
}
