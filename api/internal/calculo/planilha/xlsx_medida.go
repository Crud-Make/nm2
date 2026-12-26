package planilha

import (
	"math"
	"strings"
)

// Limites da largura de coluna, em caracteres: texto longo quebra em vez de alargar a folha.
const (
	larguraMinima = 8
	larguraTexto  = 60
	larguraNumero = 24
	larguraRotulo = 28
	alturaLinha   = 15
)

// medir põe em cada coluna a largura do conteúdo mais largo e em cada linha a altura do texto quebrado.
func (a *aba) medir() {
	mesclada := map[int]bool{}
	for _, n := range a.mesclas {
		mesclada[n] = true
	}
	for n, linha := range a.linhas {
		if mesclada[n] || (len(linha) > 0 && (linha[0].papel == papelTitulo || linha[0].papel == papelSecao)) {
			continue
		}
		for i, c := range linha {
			for len(a.larguras) <= i {
				a.larguras = append(a.larguras, larguraMinima)
			}
			a.larguras[i] = max(a.larguras[i], larguraDe(c))
		}
	}
	a.alturas = map[int]float64{}
	for n, linha := range a.linhas {
		if linhas := a.linhasDeTexto(linha, mesclada[n]); linhas > 1 {
			a.alturas[n] = float64(linhas * alturaLinha)
		}
	}
}

// larguraDe é o comprimento do valor como o Excel o mostra, com folga; o negrito ocupa um pouco mais.
func larguraDe(c celula) float64 {
	w := float64(len([]rune(formatar(c.tipo, c.valor)))) + 3
	if c.papel == papelCabecalho || c.papel == papelNegrito || c.papel == papelTotal {
		w *= 1.1
	}
	limite := float64(larguraNumero)
	switch {
	case c.papel == papelCabecalho:
		limite = larguraRotulo
	case formatoDe(c.tipo, c.valor) == "":
		limite = larguraTexto
	}
	return math.Ceil(min(max(w, larguraMinima), limite))
}

// linhasDeTexto estima quantas linhas o texto mais longo da linha ocupa depois de quebrar na largura da coluna.
func (a *aba) linhasDeTexto(linha []celula, mesclada bool) int {
	maior := 1
	for i, c := range linha {
		if formatoDe(c.tipo, c.valor) != "" || c.valor == "" || i >= len(a.larguras) {
			continue
		}
		w := a.larguras[i]
		if mesclada {
			w = soma(a.larguras)
		}
		n := 0
		for _, trecho := range strings.Split(c.valor, "\n") {
			n += max(1, int(math.Ceil(float64(len([]rune(trecho)))*0.9/(w-3))))
		}
		maior = max(maior, n)
	}
	return maior
}
