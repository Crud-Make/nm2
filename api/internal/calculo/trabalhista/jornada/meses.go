package jornada

import (
	"math/big"
	"strconv"
	"time"
)

// maxHorasMes é o teto de horas de um mês (24 × 31).
var maxHorasMes = rat(744)

// montarMeses cria uma competência por mês do período e preenche as horas.
func (p *pedido) montarMeses() error {
	if len(p.e.HorasExtras) > 0 && p.e.JornadaTipo != nil {
		return campo("jornadaTipo", "informe as horas por competência ou a jornada-tipo, não os dois")
	}
	if p.e.IntervaloMinutos < 0 || p.e.IntervaloMinutos > 240 {
		return campo("intervaloMinutos", "entre 0 e 240 minutos por dia")
	}
	for m := mesDe(p.de); m <= mesDe(p.ate); m++ {
		de, ate := maxData(m.inicio(), p.de), minData(m.fim(), p.ate)
		u, r := p.cal.contar(de, ate)
		p.meses = append(p.meses, mesApurado{m: m, de: de, ate: ate, q50: new(big.Rat), q100: new(big.Rat),
			qNot: new(big.Rat), qHENot: new(big.Rat), uteis: u, repousos: r, intervaloMin: p.e.IntervaloMinutos, diasTrab: u})
	}
	if p.e.JornadaTipo != nil {
		return p.apurarJornada()
	}
	for i, h := range p.e.HorasExtras {
		if err := p.preencher(strconv.Itoa(i), h); err != nil {
			return err
		}
	}
	return nil
}

func (p *pedido) preencher(i string, h HorasDoMes) error {
	pre := "horasExtras[" + i + "]."
	m, ok := lerMes(h.Competencia)
	if !ok || m < mesDe(p.de) || m > mesDe(p.ate) {
		return campo(pre+"competencia", "use aaaa-mm dentro do período do pedido")
	}
	ma := &p.meses[m-mesDe(p.de)]
	if h.Competencia != ma.m.String() || ma.preenchido() {
		return campo(pre+"competencia", "competência repetida")
	}
	qs := []struct {
		chave string
		v     *big.Rat
		dst   *big.Rat
	}{{"he50", h.HE50, ma.q50}, {"he100", h.HE100, ma.q100}, {"horasNoturnas", h.HorasNoturnas, ma.qNot}, {"heNoturnas", h.HENoturnas, ma.qHENot}}
	for _, q := range qs {
		if q.v == nil {
			continue
		}
		if q.v.Sign() < 0 || q.v.Cmp(maxHorasMes) > 0 {
			return campo(pre+q.chave, "entre 0 e 744 horas no mês")
		}
		q.dst.Set(q.v)
	}
	return p.preencherDias(pre, h, ma)
}

func (p *pedido) preencherDias(pre string, h HorasDoMes, ma *mesApurado) error {
	dias := []struct {
		chave   string
		v, maxi int
		dst     *int
	}{{"diasUteis", h.DiasUteis, 31, &ma.uteis}, {"repousos", h.Repousos, 31, &ma.repousos},
		{"intervaloMinutos", h.IntervaloMinutos, 240, &ma.intervaloMin}, {"diasTrabalhados", h.DiasTrabalhados, 31, &ma.diasTrab}}
	for _, d := range dias {
		if d.v < 0 || d.v > d.maxi {
			return campo(pre+d.chave, "entre 0 e "+strconv.Itoa(d.maxi))
		}
		if d.v > 0 {
			*d.dst = d.v
		}
	}
	if ma.uteis+ma.repousos > 31 {
		return campo(pre+"repousos", "dias úteis e repousos passam de 31")
	}
	ma.marca = true
	return nil
}

func (ma *mesApurado) preenchido() bool { return ma.marca }

func maxData(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func minData(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
