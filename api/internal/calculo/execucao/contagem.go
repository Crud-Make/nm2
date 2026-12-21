package execucao

import (
	"fmt"
	"math/big"
	"time"
)

// Modos de contagem (cenário 30): calendário do CP arts. 10 e 11 (padrão) ou dias corridos do SEEU (365/30).
const (
	modoCalendario = "calendario"
	modoDias       = "dias_corridos"
)

// quantidade é um tempo de pena: meses de calendário e dias. No modo de dias corridos, meses é sempre 0.
type quantidade struct{ meses, dias int }

func (q quantidade) mais(o quantidade) quantidade {
	return quantidade{meses: q.meses + o.meses, dias: q.dias + o.dias}
}

// String mostra o tempo como a planilha lê: "2a 4m 10d" ou "851 dias".
func (q quantidade) String() string {
	if q.meses == 0 {
		return fmt.Sprintf("%d dias", q.dias)
	}
	return fmt.Sprintf("%da %dm %dd", q.meses/12, q.meses%12, q.dias)
}

// peso é o tempo em dias com mês de 30 (no modo de dias corridos, os próprios dias).
func (q quantidade) peso() int64 { return int64(q.meses*30 + q.dias) }

// pena converte anos, meses e dias no modo: dias corridos (ano 365, mês 30) ou meses e dias de calendário.
func pena(modo string, anos, meses, dias int) quantidade {
	if modo == modoDias {
		return quantidade{dias: anos*365 + meses*30 + dias}
	}
	return quantidade{meses: anos*12 + meses, dias: dias}
}

func piso(r *big.Rat) int { return int(new(big.Int).Quo(r.Num(), r.Denom()).Int64()) }

// fracao aplica o percentual e despreza a fração de dia (CP art. 11). No calendário, segue a calculadora penal do CNJ:
// a pena vira dias de 30 por mês (ano de 360), a fração volta a meses e dias e é somada pelo calendário.
func fracao(modo string, pct *big.Rat, q quantidade) quantidade {
	n := piso(new(big.Rat).Mul(pct, big.NewRat(q.peso(), 1)))
	if modo == modoDias {
		return quantidade{dias: n}
	}
	return quantidade{meses: n / 30, dias: n % 30}
}

// correspondente é o mesmo dia n meses depois; sem esse dia no mês, o primeiro dia do mês seguinte.
func correspondente(base time.Time, meses int) time.Time {
	primeiro := time.Date(base.Year(), base.Month()+time.Month(meses), 1, 0, 0, 0, 0, time.UTC)
	if base.Day() > primeiro.AddDate(0, 1, -1).Day() {
		return primeiro.AddDate(0, 1, 0)
	}
	return primeiro.AddDate(0, 0, base.Day()-1)
}

// avancar é o último dia do período que começa na base (o dia do começo conta, CP art. 10).
func avancar(base time.Time, q quantidade) time.Time {
	return correspondente(base, q.meses).AddDate(0, 0, q.dias-1)
}

func diasEntre(de, ate time.Time) int { return int(ate.Sub(de).Hours() / 24) }

// distancia é o tempo de de até ate, inclusive os dois, no modo da conta.
func distancia(modo string, de, ate time.Time) quantidade {
	fim := ate.AddDate(0, 0, 1)
	if !fim.After(de) {
		return quantidade{}
	}
	if modo == modoDias {
		return quantidade{dias: diasEntre(de, fim)}
	}
	m := (fim.Year()-de.Year())*12 + int(fim.Month()-de.Month())
	for m > 0 && correspondente(de, m).After(fim) {
		m--
	}
	return quantidade{meses: m, dias: diasEntre(correspondente(de, m), fim)}
}

// mediaPonderada é o percentual único sobre a pena remanescente de várias condenações, pesado pela pena de cada uma.
func mediaPonderada(pcts []*big.Rat, penas []quantidade) *big.Rat {
	soma, pesos := new(big.Rat), int64(0)
	for i, p := range pcts {
		soma.Add(soma, new(big.Rat).Mul(p, big.NewRat(penas[i].peso(), 1)))
		pesos += penas[i].peso()
	}
	return soma.Quo(soma, big.NewRat(pesos, 1))
}
