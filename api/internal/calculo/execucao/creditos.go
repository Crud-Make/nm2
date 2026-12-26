package execucao

import (
	"fmt"
	"slices"
	"time"
)

// creditos é a pena cumprida fora da prisão contada: detração e remição, e o que as faltas graves tiraram da remição.
type creditos struct {
	detracao, detracaoIgnorada, remicao int
	perdas                              []int // uma por falta, na ordem de data
}

// contarCreditos soma a detração (CP 42), a remição (LEP 126) e as perdas por falta grave (LEP 127).
func contarCreditos(p pedido) (creditos, error) {
	c := creditos{remicao: remidos(p, time.Time{})}
	c.detracao, c.detracaoIgnorada = detracao(p)
	antes := 0
	for _, f := range p.faltas {
		teto := (remidos(p, f.data) - antes) / 3
		perda := map[string]int{perdaUmTerco: teto, perdaNenhuma: 0, perdaInformada: f.dias}[f.perda]
		if perda > teto {
			return c, erro(fmt.Sprintf("faltasGraves[%d].diasPerdidos", f.ordem),
				fmt.Sprintf("até 1/3 do tempo remido até a falta: no máximo %d dias (LEP art. 127)", teto))
		}
		c.perdas = append(c.perdas, perda)
		antes += perda
	}
	return c, nil
}

// ate é o crédito que vale numa data-base: detração e remição, menos as perdas das faltas até a data (zero: todas).
func (c creditos) ate(p pedido, d time.Time) int {
	total := c.detracao + c.remicao
	for i, f := range p.faltas {
		if d.IsZero() || !f.data.After(d) {
			total -= c.perdas[i]
		}
	}
	return total
}

// remidos são os dias de remição lançados até a data (zero: todos); o resto das horas e dias passa ao seguinte.
func remidos(p pedido, ate time.Time) int {
	var dias, trabalho, horas, obras int
	for _, r := range p.remicoes {
		if !ate.IsZero() && !r.data.IsZero() && r.data.After(ate) {
			continue
		}
		switch r.tipo {
		case remicaoDias:
			dias += r.qtd
		case remicaoTrabalho:
			trabalho += r.qtd
		case remicaoEstudo:
			horas += r.qtd
		case remicaoLeitura:
			obras += r.qtd
		}
	}
	estudo := horas / 12
	if p.concluiu {
		estudo += estudo / 3
	}
	return dias + trabalho/3 + estudo + obras*4
}

// detracao une os períodos sobrepostos; o de outro processo só conta se algum fato é anterior à prisão.
func detracao(p pedido) (contados, ignorados int) {
	var ps []periodo
	for _, d := range p.detracoes {
		if d.outroProcesso && !slices.ContainsFunc(p.condenacoes, func(c condenacao) bool { return c.fato.Before(d.de) }) {
			ignorados += diasEntre(d.de, d.ate) + 1
			continue
		}
		ps = append(ps, d)
	}
	slices.SortFunc(ps, func(a, b periodo) int { return a.de.Compare(b.de) })
	var fim time.Time
	for _, d := range ps {
		de := d.de
		if !fim.IsZero() && !de.After(fim) {
			de = fim.AddDate(0, 0, 1)
		}
		if !d.ate.Before(de) {
			contados += diasEntre(de, d.ate) + 1
		}
		if d.ate.After(fim) {
			fim = d.ate
		}
	}
	return contados, ignorados
}

// diasDeFuga: dias da evasão até a véspera da recaptura, das fugas que começam entre de e ate.
func diasDeFuga(p pedido, de, ate time.Time) int {
	n := 0
	for _, f := range p.fugas {
		if !f.de.Before(de) && !f.de.After(ate) {
			n += diasEntre(f.de, f.ate)
		}
	}
	return n
}

// esticar empurra a data pelos dias de fuga do período, de novo até parar (fuga que cai no trecho acrescido).
func esticar(p pedido, base, x time.Time) time.Time {
	fim := x
	for {
		novo := x.AddDate(0, 0, diasDeFuga(p, base, fim))
		if novo.Equal(fim) {
			return fim
		}
		fim = novo
	}
}
