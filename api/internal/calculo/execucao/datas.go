package execucao

import (
	"fmt"
	"math/big"
	"strings"
	"time"
)

// evento é uma linha da tabela "Datas".
type evento struct {
	chave, nome, fracao, fundamento, obs string
	data                                 time.Time
}

// conta são as datas de um modo de contagem.
type conta struct {
	p          pedido
	modo       string
	penas      []quantidade
	total      quantidade
	escolhas   []escolha
	cred       creditos
	eventos    []evento
	termino    time.Time
	limitado   bool
	anosLimite int
}

// contar monta as datas no modo: progressões, livramento, saída temporária e término.
func contar(p pedido, modo string, esc []escolha, cred creditos) conta {
	c := conta{p: p, modo: modo, escolhas: esc, cred: cred}
	for _, x := range p.condenacoes {
		q := pena(modo, x.anos, x.meses, x.dias)
		c.penas = append(c.penas, q)
		c.total = c.total.mais(q)
	}
	c.terminar()
	semiaberto := c.progredir()
	c.livramento()
	c.saidaTemporaria(semiaberto)
	c.eventos = append(c.eventos, c.eventoTermino())
	return c
}

// termo é o fim da pena total com o crédito válido na data d, sem o limite do art. 75 (Súmula 715 STF).
func (c conta) termo(d time.Time) time.Time {
	x := avancar(c.p.inicio, c.total).AddDate(0, 0, -c.cred.ate(c.p, d))
	return esticar(c.p, c.p.inicio, x)
}

// remanescente é a pena que falta a partir da base, sem os dias de fuga posteriores (LEP 112 §6º).
func (c conta) remanescente(base time.Time) quantidade {
	t := c.termo(base)
	t = t.AddDate(0, 0, -diasDeFuga(c.p, base, t))
	return distancia(c.modo, base, t)
}

// somaPorCondenacao é Σ fração × pena de cada condenação (Tema 1.354 STJ; cenário 31).
func (c conta) somaPorCondenacao(pcts []*big.Rat) quantidade {
	var q quantidade
	for i, pct := range pcts {
		q = q.mais(fracao(c.modo, pct, c.penas[i]))
	}
	return q
}

func (c conta) pcts() []*big.Rat {
	out := make([]*big.Rat, len(c.escolhas))
	for i, e := range c.escolhas {
		out[i] = e.regra.pct
	}
	return out
}

// requisito é a data em que se cumpre q a partir da base, já com o crédito, empurrada pelas fugas.
func (c conta) requisito(base time.Time, q quantidade, credito int) time.Time {
	x := avancar(base, q).AddDate(0, 0, -credito)
	if x.Before(base) {
		x = base
	}
	return esticar(c.p, base, x)
}

// comRemicao é o requisito com a remição posterior à base: ela é pena cumprida (LEP art. 128) e conta inteira, na data
// dela, em vez de só reduzir a pena remanescente.
func (c conta) comRemicao(base time.Time, q quantidade, credito int) time.Time {
	x := c.requisito(base, q, credito)
	for _, r := range c.p.remicoes { // em ordem de data
		if !r.data.After(base) || !r.data.Before(x) {
			continue
		}
		x = c.requisito(base, q, credito+remidos(c.p, r.data)-remidos(c.p, base))
		if x.Before(r.data) {
			x = r.data
		}
	}
	return x
}

// progredir calcula cada progressão; devolve o dia da entrada no semiaberto (zero se não passa por ele).
func (c *conta) progredir() time.Time {
	seq := []string{regimeFechado, regimeSemiaberto, regimeAberto}
	ini := map[string]int{regimeFechado: 0, regimeSemiaberto: 1, regimeAberto: 2}[c.p.regime]
	var semiaberto time.Time
	if c.p.regime == regimeSemiaberto {
		semiaberto = c.p.inicio
	}
	base, primeira, prox := c.p.inicio, true, 0
	for k := 0; k < progressoesDoRegime(c.p.regime); k++ {
		x, req, motivo := c.umaProgressao(&base, &primeira, &prox)
		if n := remidos(c.p, x) - remidos(c.p, base); n > 0 {
			motivo = strings.TrimPrefix(motivo+"; remição posterior à data-base: "+itoa(n)+" dias", "; ")
		}
		c.eventos = append(c.eventos, c.eventoProgressao(k, seq[ini+k], seq[ini+k+1], x, req, motivo))
		if seq[ini+k+1] == regimeSemiaberto {
			semiaberto = x
		}
		base, primeira = x.AddDate(0, 0, 1), false
		if c.p.base == baseDecisao && k < len(c.p.progressoes) {
			base = c.p.progressoes[k]
		}
	}
	return semiaberto
}

// umaProgressao acha a data do requisito; falta grave até ela reinicia a base na data da falta (Súmula 534 STJ).
func (c *conta) umaProgressao(base *time.Time, primeira *bool, prox *int) (time.Time, quantidade, string) {
	motivo := ""
	for {
		var x time.Time
		var req quantidade
		if *primeira {
			req = c.somaPorCondenacao(c.pcts())
			x = c.comRemicao(*base, req, c.cred.ate(c.p, *base))
		} else {
			req = fracao(c.modo, mediaPonderada(c.pcts(), c.penas), c.remanescente(*base))
			x = c.comRemicao(*base, req, 0)
		}
		for *prox < len(c.p.faltas) && c.p.faltas[*prox].data.Before(*base) {
			*prox++
		}
		if *prox < len(c.p.faltas) && !c.p.faltas[*prox].data.After(x) {
			*base, *primeira = c.p.faltas[*prox].data, false
			motivo = "data-base reiniciada pela falta grave de " + formatar(*base) + " (LEP art. 112, §6º)"
			if base.After(c.p.hoje) {
				motivo += ", falta futura (simulação)"
			}
			*prox++
			continue
		}
		return x, req, motivo
	}
}

func (c conta) eventoProgressao(k int, de, para string, x time.Time, req quantidade, motivo string) evento {
	e := evento{chave: fmt.Sprintf("progressao%d", k+1), nome: fmt.Sprintf("%dª progressão (%s → %s)", k+1, de, para),
		fracao: c.textoFracao(), data: x, fundamento: c.incisos() + "; Tema 1.354 STJ"}
	e.obs = "requisito: " + req.String()
	if motivo != "" {
		e.obs += "; " + motivo
	}
	if k < len(c.p.progressoes) {
		e.obs += "; obtida em " + formatar(c.p.progressoes[k])
	}
	if x.After(c.termino) {
		e.obs += "; depois do término da pena"
	}
	return e
}

// textoFracao mostra a fração de uma condenação, ou a soma por condenação quando há várias.
func (c conta) textoFracao() string {
	if len(c.escolhas) == 1 {
		return c.escolhas[0].regra.texto
	}
	m := mediaPonderada(c.pcts(), c.penas)
	return "Σ por condenação (média " + m.Mul(m, big.NewRat(100, 1)).FloatString(2) + "%)"
}

func (c conta) incisos() string {
	vistos := map[string]bool{}
	out := ""
	for _, e := range c.escolhas {
		if vistos[e.regra.inciso] {
			continue
		}
		vistos[e.regra.inciso] = true
		if out != "" {
			out += "; "
		}
		out += e.regra.inciso
	}
	return out
}
