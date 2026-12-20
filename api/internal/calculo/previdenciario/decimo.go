package previdenciario

import "math/big"

// decimo é o abono anual de um ano (Lei 8.213/91, art. 40).
type decimo struct {
	ano    int
	meses  int
	base   *big.Rat
	devido *big.Rat
}

// calcularDecimos devolve o 13º de cada ano: renda de dezembro × meses/12, contando o mês com 15 dias ou mais
// (Lei 4.090/62, art. 1º, §2º). No ano final sem dezembro, só se o benefício cessou e a D13 é proporcional,
// com a renda do último mês. Benefício assistencial não tem 13º.
func calcularDecimos(p pedido, rendas []rendaDoMes) []decimo {
	if p.assistencial || len(rendas) == 0 {
		return nil
	}
	porMes := map[mes]rendaDoMes{}
	for _, r := range rendas {
		porMes[r.m] = r
	}
	ini, fim := mesDe(p.dib), mesDe(p.fim)
	var out []decimo
	for ano := ini.ano(); ano <= fim.ano(); ano++ {
		dezembro := mes(ano*12 + 11)
		base, ok := porMes[dezembro]
		if !ok && !(p.decimoProp && p.f.Cessou) {
			continue
		}
		if !ok {
			base = porMes[fim]
		}
		n := mesesComDireito(p, max(ini, mes(ano*12)), min(fim, dezembro))
		if n == 0 {
			continue
		}
		out = append(out, decimo{ano: ano, meses: n, base: base.mensal,
			devido: centavos(vezes(base.mensal, big.NewRat(int64(n), 12)))})
	}
	return out
}

// mesesComDireito conta os meses de de a ate com 15 dias ou mais de benefício, em dias do calendário.
func mesesComDireito(p pedido, de, ate mes) int {
	n := 0
	for m := de; m <= ate; m++ {
		primeiro, ultimo := 1, m.dias()
		if m == mesDe(p.dib) {
			primeiro = p.dib.Day()
		}
		if m == mesDe(p.fim) {
			ultimo = p.fim.Day()
		}
		if ultimo-primeiro+1 >= 15 {
			n++
		}
	}
	return n
}
