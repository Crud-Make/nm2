package execucao

import (
	"math/big"
	"strings"
	"time"
)

// Datas de corte confirmadas no DOU (criminal.md §2.1 e conferência de 20/12/2026).
var (
	vigencia13964 = dia(2020, 1, 23) // limite de 40 anos (CP art. 75, red. Lei 13.964/2019)
	vigencia14843 = dia(2024, 4, 11) // LEP art. 122, §2º (Lei 14.843/2024)
)

// terminar fixa o término: pena total menos créditos, limitado a 40 anos de cumprimento (30 para fatos antigos).
func (c *conta) terminar() {
	c.anosLimite = 30
	for _, x := range c.p.condenacoes {
		if !x.fato.Before(vigencia13964) {
			c.anosLimite = 40
		}
	}
	c.termino = c.termo(time.Time{})
	limite := c.requisito(c.p.inicio, pena(c.modo, c.anosLimite, 0, 0), c.cred.ate(c.p, time.Time{}))
	if limite.Before(c.termino) {
		c.termino, c.limitado = limite, true
	}
}

func (c conta) eventoTermino() evento {
	e := evento{chave: "termino", nome: "Término da pena", fracao: "pena total " + c.total.String(), data: c.termino,
		fundamento: "CP arts. 10, 42 e 75; LEP arts. 126 a 128"}
	if c.limitado {
		e.obs = "limitado a " + itoa(c.anosLimite) + " anos de cumprimento (CP art. 75); benefícios sobre a pena total (Súmula 715 STF)"
	}
	return e
}

// livramento: Σ fração do CP 83 por condenação, mais um dia ("mais de"); a falta grave não interrompe (Súmula 441
// STJ), mas o livramento espera 12 meses sem falta (CP 83, III, b).
func (c *conta) livramento() {
	e := evento{chave: "livramento", nome: "Livramento condicional", fundamento: "CP arts. 83 e 84; LEP art. 131"}
	var fracs []*big.Rat
	var textos []string
	for i, x := range c.p.condenacoes {
		f, texto, ok := fracaoLivramento(x, c.escolhas[i], c.p)
		if !ok {
			e.fracao, e.obs = "—", texto
			c.eventos = append(c.eventos, e)
			return
		}
		fracs, textos = append(fracs, f), append(textos, texto)
	}
	if avancar(c.p.inicio, c.total).Before(avancar(c.p.inicio, pena(c.modo, 2, 0, 0))) {
		e.fracao, e.obs = "—", "não cabe: pena total inferior a 2 anos (CP art. 83, caput)"
		c.eventos = append(c.eventos, e)
		return
	}
	e.fracao = unicos(textos)
	req := c.somaPorCondenacao(fracs).mais(quantidade{dias: 1})
	e.data = c.requisito(c.p.inicio, req, c.cred.ate(c.p, time.Time{}))
	e.obs = "requisito: " + req.String()
	if n := len(c.p.faltas); n > 0 {
		f := c.p.faltas[n-1].data
		if livre := avancar(f.AddDate(0, 0, 1), quantidade{meses: 12}).AddDate(0, 0, 1); livre.After(e.data) {
			e.data = livre
			e.obs += "; 12 meses sem falta grave desde " + formatar(f) + " (CP art. 83, III, b)"
		}
	}
	c.eventos = append(c.eventos, e)
}

// saidaTemporaria: só no semiaberto; 1/6 (primário) ou 1/4 (reincidente) da pena, contado o fechado (Súmula 40 STJ).
func (c *conta) saidaTemporaria(semiaberto time.Time) {
	e := evento{chave: "saidaTemporaria", nome: "Saída temporária", fundamento: "LEP arts. 122 e 123; Súmula 40 STJ"}
	frac, texto := big.NewRat(1, 6), "1/6"
	for _, x := range c.p.condenacoes {
		if (x.perfil.hediondoAmplo() || x.perfil.violencia) && !x.fato.Before(vigencia14843) {
			e.fracao, e.obs = "—", "vedada: crime hediondo ou com violência ou grave ameaça (LEP art. 122, §2º, Lei 14.843/2024)"
			c.eventos = append(c.eventos, e)
			return
		}
		if !x.perfil.primario() {
			frac, texto = big.NewRat(1, 4), "1/4"
		}
	}
	e.fracao = texto
	if semiaberto.IsZero() {
		e.obs = "não cabe: o cumprimento não passa pelo semiaberto"
		c.eventos = append(c.eventos, e)
		return
	}
	req := fracao(c.modo, frac, c.total)
	e.data, e.obs = c.requisito(c.p.inicio, req, c.cred.ate(c.p, time.Time{})), "requisito: "+req.String()
	if semiaberto.After(e.data) {
		e.data, e.obs = semiaberto, e.obs+"; a partir da entrada no semiaberto"
	}
	c.eventos = append(c.eventos, e)
}

// unicos junta os textos sem repetir.
func unicos(textos []string) string {
	var out []string
	for _, t := range textos {
		if !strings.Contains(strings.Join(out, "|"), t) {
			out = append(out, t)
		}
	}
	return strings.Join(out, "; ")
}
