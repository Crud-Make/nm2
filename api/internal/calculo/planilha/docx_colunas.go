package planilha

import (
	"strings"
	"unicode/utf8"
)

// Medidas para repartir a largura: décimos de twip por caractere a cada meio-ponto de fonte (Calibri, folgado para o negrito),
// a margem interna da célula e o teto, em caracteres, da coluna de texto (acima disso o texto quebra em linhas).
const (
	decimosPorCaractere = 55
	margemDaColuna      = 2*57 + 30
	textoMaximo         = 32
)

// medidaDaColuna é o que a coluna pede: número não quebra (precisa do valor inteiro); texto quebra até a maior palavra.
type medidaDaColuna struct {
	numero         bool
	minimo, desejo int // em caracteres
}

// textoLegivel: em caracteres, a largura abaixo da qual a coluna de texto vira uma palavra por linha.
const textoLegivel = 14

// cabeNaLargura diz se os números inteiros e o texto com largura legível cabem na largura da tabela.
func cabeNaLargura(t tabelaDoc) bool {
	medidas, tam := medirColunas(t, len(t.cab))
	soma := 0
	for _, m := range medidas {
		c := m.desejo
		if !m.numero {
			c = max(m.minimo, min(m.desejo, textoLegivel))
		}
		soma += emTwips(c, tam)
	}
	return soma <= t.largura
}

func emTwips(caracteres, tam int) int {
	return caracteres*tam*decimosPorCaractere/10 + margemDaColuna
}

// largurasDasColunas dá às colunas de número a largura do maior valor e reparte o resto entre as de texto.
func largurasDasColunas(t tabelaDoc, n int) []int {
	medidas, tam := medirColunas(t, n)
	fixo, desejoTexto := 0, 0
	for _, m := range medidas {
		if m.numero {
			fixo += emTwips(m.desejo, tam)
		} else {
			desejoTexto += emTwips(m.desejo, tam)
		}
	}
	larguras := make([]int, n)
	sobra := t.largura - fixo
	for i, m := range medidas {
		switch {
		case fixo+desejoTexto <= t.largura || desejoTexto == 0:
			larguras[i] = emTwips(m.desejo, tam)
		case m.numero:
			larguras[i] = emTwips(m.desejo, tam)
		default:
			larguras[i] = max(emTwips(m.minimo, tam), sobra*emTwips(m.desejo, tam)/max(desejoTexto, 1))
		}
	}
	return ajustarAoTotal(larguras, t.largura)
}

// ajustarAoTotal estica ou encolhe as colunas na mesma proporção para somarem a largura da tabela.
func ajustarAoTotal(larguras []int, total int) []int {
	soma := 0
	for _, w := range larguras {
		soma += w
	}
	for i := range larguras {
		larguras[i] = larguras[i] * total / max(soma, 1)
	}
	return larguras
}

func medirColunas(t tabelaDoc, n int) ([]medidaDaColuna, int) {
	medidas := make([]medidaDaColuna, n)
	tam := 0
	todas := append(append([][]celulaDoc{t.cab}, t.linhas...), t.total)
	for i := range n {
		m := medidaDaColuna{minimo: 4, desejo: 4}
		for k, l := range todas {
			if i >= len(l) {
				continue
			}
			c := l[i]
			tam = max(tam, c.e.tamanho)
			palavra := maiorPalavra(c.texto)
			m.minimo = max(m.minimo, palavra)
			if k == 0 {
				m.desejo = max(m.desejo, palavra)
				m.numero = c.e.direita
				continue
			}
			m.numero = m.numero || c.e.direita && t.semCab
			m.desejo = max(m.desejo, utf8.RuneCountInString(c.texto))
		}
		if !m.numero {
			m.minimo, m.desejo = min(m.minimo, textoMaximo/2), min(m.desejo, textoMaximo)
		}
		medidas[i] = m
	}
	return medidas, cmp0(tam, tamanhoTexto)
}

func maiorPalavra(s string) int {
	m := 0
	for _, w := range strings.Fields(s) {
		m = max(m, utf8.RuneCountInString(w))
	}
	return m
}
