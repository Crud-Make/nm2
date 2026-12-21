package prescricaopenal

import (
	"math/big"
	"time"
)

// vigencia15160 é o início da Lei 15.160/2025 (DOU de 04/07/2025), que tirou da redução do CP art. 115 o crime com
// violência sexual contra a mulher; lei mais grave, não retroage.
var vigencia15160 = time.Date(2025, 7, 4, 0, 0, 0, 0, time.UTC)

// prazo é o prazo de uma espécie: a linha do art. 109 e os ajustes dos arts. 110 e 115.
type prazo struct {
	linha        linha109
	meses        int
	metade       bool
	reincidencia bool
}

// calcularPrazo aplica a tabela, a metade do art. 115 e, só na executória, o 1/3 do reincidente (CP art. 110).
func calcularPrazo(p pedido, pena *big.Rat, executoria bool) prazo {
	pz := prazo{linha: linhaDoPrazo(pena, p.fato)}
	pz.meses = pz.linha.prazoMeses
	if pz.metade = reducaoPelaIdade(p) == reduzido; pz.metade {
		pz.meses /= 2
	}
	if pz.reincidencia = executoria && p.reincidente; pz.reincidencia {
		pz.meses = pz.meses * 4 / 3 // todos os prazos da tabela, inteiros ou pela metade, são múltiplos de 3 meses
	}
	return pz
}

// Resultados da conferência do CP art. 115.
const (
	semNascimento = "sem nascimento"
	semIdade      = "fora das idades"
	excecao15160  = "exceção da Lei 15.160/2025"
	reduzido      = "reduzido"
)

// reducaoPelaIdade: menor de 21 no fato ou maior de 70 na sentença (primeira condenação), salvo a exceção de 2025.
func reducaoPelaIdade(p pedido) string {
	if p.nascReu.IsZero() {
		return semNascimento
	}
	if !menorDe21(p) && !maiorDe70(p) {
		return semIdade
	}
	if p.violSexual && !p.fato.Before(vigencia15160) {
		return excecao15160
	}
	return reduzido
}

func menorDe21(p pedido) bool { return p.fato.Before(p.nascReu.AddDate(21, 0, 0)) }

func maiorDe70(p pedido) bool {
	c := primeiraCondenacao(p)
	return !c.IsZero() && !c.Before(p.nascReu.AddDate(70, 0, 0))
}
