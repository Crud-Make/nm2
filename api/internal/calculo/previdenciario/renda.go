package previdenciario

import (
	"fmt"
	"math/big"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Ajustes da renda do mês.
const (
	ajustePiso = "piso"
	ajusteTeto = "teto"
)

// rendaDoMes é a renda devida numa competência.
type rendaDoMes struct {
	m        mes
	reajuste *big.Rat // % aplicado em janeiro; nil nos outros meses
	mensal   *big.Rat // renda do mês inteiro, já com piso e teto
	devido   *big.Rat // mensal × dias/30 nas pontas (D4)
	dias     int
	ajuste   string
}

// calcularRenda monta a renda mês a mês da DIB à data final: RMI, reajuste de janeiro pelo INPC (art. 41-A),
// teto do ano no reajuste (§1º), piso do salário mínimo do mês (CF art. 201 §2º) no benefício que substitui o salário;
// BPC é sempre 1 SM.
func calcularRenda(p pedido, s *series) ([]rendaDoMes, []string) {
	ini, fim := mesDe(p.dib), mesDe(p.fim)
	var avisos []string
	cadeia := p.rmi
	out := make([]rendaDoMes, 0, int(fim-ini)+1)
	for m := ini; m <= fim; m++ {
		r := rendaDoMes{m: m}
		sm := s.valor(motor.SerieSalarioMinimo, m)
		if p.assistencial {
			r.mensal, r.ajuste = sm, ajustePiso
		} else {
			if m != ini && m.mesDoAno() == 1 {
				r.reajuste = reajuste(s, ini, m, p.reajusteProp && m.ano() == ini.ano()+1)
				cadeia = centavos(vezes(cadeia, umMais(r.reajuste)))
				if t, ok := tetoDoAno(m.ano()); !ok {
					avisos = append(avisos, fmt.Sprintf("Teto do INSS de %d não conferido na portaria; não aplicado.", m.ano()))
				} else if cadeia.Cmp(t) > 0 {
					cadeia, r.ajuste = t, ajusteTeto
				}
			}
			r.mensal = cadeia
			if !p.f.PodeSerMenorQueOMinimo && sm.Cmp(cadeia) > 0 {
				r.mensal, r.ajuste = sm, ajustePiso
			}
		}
		r.dias = diasDevidos(p, m)
		r.devido = centavos(vezes(r.mensal, big.NewRat(int64(r.dias), 30)))
		out = append(out, r)
	}
	return out, avisos
}

// reajuste é o % de janeiro do mês m, a 2 casas como a Portaria publica: o INPC acumulado do ano anterior ou,
// no primeiro reajuste proporcional, do mês da DIB a dezembro (Portaria MPS/MF 13/2026, Anexo I).
func reajuste(s *series, dib, janeiro mes, proporcional bool) *big.Rat {
	de := janeiro - 12
	if proporcional {
		de = dib
	}
	return reajusteAcumulado(s, de, janeiro-1)
}

// reajusteAcumulado é (∏ (1 + INPC/100) − 1) × 100 de de até ate, arredondado a 2 casas.
func reajusteAcumulado(s *series, de, ate mes) *big.Rat {
	f := rat(1)
	for m := de; m <= ate; m++ {
		f.Mul(f, umMais(s.valor(motor.SerieINPC, m)))
	}
	return casas(vezes(f.Sub(f, rat(1)), rat(100)), 2, false)
}

// diasDevidos conta os dias do mês em base 30 (D4): no mês da DIB desde o dia da DIB, no último mês até a data
// final; o último dia do mês vale 30. Mês integral ou critério "integral" dá 30.
func diasDevidos(p pedido, m mes) int {
	if !p.proRata {
		return 30
	}
	de, ate := 1, 30
	if m == mesDe(p.dib) {
		de = min(p.dib.Day(), 30)
	}
	if m == mesDe(p.fim) && p.fim.Day() < m.dias() {
		ate = min(p.fim.Day(), 30)
	}
	return ate - de + 1
}
