package jornada

import (
	"math/big"
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// fatorAviso é a parte do aviso indenizado por modalidade (0 = sem aviso indenizado; trabalhista.md §2.1).
var fatorAviso = map[string]*big.Rat{"sem_justa_causa": rat(1), "rescisao_indireta": rat(1),
	"acordo_484A": fracao(1, 2), "culpa_reciproca": fracao(1, 2)}

// fatorProporcional é a parte do 13º e das férias proporcionais da rescisão (Lei 4.090 art. 3º; Súm. 171 e 14).
func (p *pedido) fatorProporcional() *big.Rat {
	switch p.c.Modalidade {
	case "justa_causa":
		return new(big.Rat)
	case "culpa_reciproca":
		return fracao(1, 2)
	}
	return rat(1)
}

// fimProjetado é a dispensa mais o aviso indenizado (OJ 82 SDI-1).
func (p *pedido) fimProjetado() time.Time {
	f, ok := fatorAviso[p.c.Modalidade]
	if p.c.Aviso != "indenizado" || !ok {
		return dia(p.c.Dispensa)
	}
	dias := mul(rat(int64(p.c.DiasDeAviso)), f)
	return dia(p.c.Dispensa).AddDate(0, 0, int(new(big.Int).Quo(dias.Num(), dias.Denom()).Int64()))
}

func (p *pedido) reflexoDecimo() []verba.Parcela {
	var out []verba.Parcela
	fim := p.fimProjetado()
	for ano := mesDe(p.de).ano(); ano <= mesDe(p.ate).ano(); ano++ {
		t, meses := p.somaDe(func(ma mesApurado) bool { return ma.m.ano() == ano })
		n := avosDoAno(ano, dia(p.c.Admissao), fim)
		if meses == 0 || n == 0 {
			continue
		}
		f, pago, venc := fracao(int64(n), 12), mes(ano*12+11), time.Date(ano, 12, 20, 0, 0, 0, 0, time.UTC)
		if ano >= p.c.Dispensa.Year() {
			pago, venc = mesDe(p.c.Dispensa), p.rescisao()
			if n < 12 {
				f = mul(f, p.fatorProporcional())
			}
		}
		v := p.valorar(t, meses, pago, f)
		if !zero(v) {
			out = append(out, verba.Parcela{Rubrica: "reflexo_decimo_terceiro", Descricao: "Reflexo no 13º " + strconv.Itoa(ano),
				Competencia: strconv.Itoa(ano) + "-13", Vencimento: venc, Quantidade: mediaHoras(t, meses) + "; " + strconv.Itoa(n) + "/12",
				Valor: v, Salarial: true, Tributavel: true, IncideFGTS: true, Fundamento: "Súm. 45 e 347 TST; Lei 4.090/62"})
		}
	}
	return out
}

func (p *pedido) reflexoFerias() []verba.Parcela {
	var out []verba.Parcela
	fim := p.fimProjetado()
	for ini := dia(p.c.Admissao); !ini.After(fim) && !ini.After(p.ate); ini = ini.AddDate(1, 0, 0) {
		ate := ini.AddDate(1, 0, -1)
		t, meses := p.somaDe(func(ma mesApurado) bool {
			meio := ma.de.Add(ma.ate.Sub(ma.de) / 2)
			return !meio.Before(ini) && !meio.After(ate)
		})
		n := avos(ini, minData(ate, fim))
		if meses == 0 || n == 0 {
			continue
		}
		if x, ok := p.parcelaFerias(t, meses, ini, ate, n); ok {
			out = append(out, x)
		}
	}
	return out
}

func (p *pedido) parcelaFerias(t reflexas, meses int, ini, ate time.Time, n int) (verba.Parcela, bool) {
	f := mul(fracao(int64(n), 12), fracao(4, 3))
	concessivo := ate.AddDate(1, 0, 0)
	gozada := concessivo.Before(dia(p.c.Dispensa))
	pago, venc := mesDe(concessivo), concessivo
	if !gozada {
		pago, venc = mesDe(p.c.Dispensa), p.rescisao()
		if n < 12 {
			f = mul(f, p.fatorProporcional())
		}
	}
	v := p.valorar(t, meses, pago, f)
	desc := "Reflexo em férias + 1/3 " + ini.Format("02/01/2006") + " a " + ate.Format("02/01/2006")
	x := verba.Parcela{Rubrica: "reflexo_ferias", Descricao: desc, Competencia: pago.String(), Vencimento: venc,
		Quantidade: mediaHoras(t, meses) + "; " + strconv.Itoa(n) + "/12", Valor: v, Salarial: gozada, Tributavel: gozada,
		IncideFGTS: gozada, Fundamento: "CLT art. 142 §5º; Súm. 347 TST; CF art. 7º XVII"}
	if !gozada {
		x.Descricao += " (indenizadas)"
		x.Fundamento += "; OJ 195 SDI-1; Súm. 386 STJ"
	}
	return x, !zero(v)
}

func (p *pedido) reflexoAviso() []verba.Parcela {
	f, ok := fatorAviso[p.c.Modalidade]
	if p.c.Aviso != "indenizado" || !ok || p.c.DiasDeAviso <= 0 {
		return nil
	}
	ultimo := mesDe(p.c.Dispensa)
	t, n := p.somaDe(func(ma mesApurado) bool { return ma.m <= ultimo && ma.m > ultimo-12 })
	if n == 0 {
		return nil
	}
	v := p.valorar(t, n, ultimo, mul(f, fracao(int64(p.c.DiasDeAviso), 30)))
	if zero(v) {
		return nil
	}
	return []verba.Parcela{{Rubrica: "reflexo_aviso_previo", Descricao: "Reflexo no aviso prévio indenizado",
		Competencia: ultimo.String(), Vencimento: p.rescisao(),
		Quantidade: mediaHoras(t, n) + "; " + strconv.Itoa(p.c.DiasDeAviso) + " dias", Valor: v, IncideFGTS: true,
		Fundamento: "CLT art. 487 §5º; Súm. 305 TST"}}
}
