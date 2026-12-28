package previdenciario

import (
	"math/big"
	"strconv"
	"strings"
)

// decimo é o abono anual de um ano (Lei 8.213/91, art. 40).
type decimo struct {
	ano    int
	meses  int
	base   *big.Rat
	devido *big.Rat
}

// dezembroDe é a competência de dezembro do ano, a que manda no 13º.
func dezembroDe(ano int) mes { return mes(ano*12 + 11) }

// calcularDecimos devolve o 13º de cada ano: renda de dezembro (ou do último mês, no ano em que o benefício cessou)
// × meses/12.
func calcularDecimos(p pedido, rendas []rendaDoMes) []decimo {
	porMes := map[mes]rendaDoMes{}
	for _, r := range rendas {
		porMes[r.m] = r
	}
	fim := mesDe(p.fim)
	var out []decimo
	for ano := p.dib.Year(); ano <= p.fim.Year(); ano++ {
		n := mesesDoDecimo(p, ano)
		if n == 0 {
			continue
		}
		base := porMes[min(fim, dezembroDe(ano))].mensal
		out = append(out, decimo{ano: ano, meses: n, base: base,
			devido: centavos(vezes(base, big.NewRat(int64(n), 12)))})
	}
	return out
}

// mesesDoDecimo são os avos do 13º do ano, contando o mês com 15 dias ou mais (Lei 4.090/62, art. 1º, §2º); zero é ano
// sem 13º na conta. No ano final sem dezembro, só há 13º se o benefício cessou e a D13 é proporcional. Benefício
// assistencial não tem 13º.
func mesesDoDecimo(p pedido, ano int) int {
	ini, fim, dezembro := mesDe(p.dib), mesDe(p.fim), dezembroDe(ano)
	if p.assistencial || (dezembro > fim && (!p.decimoProp || !p.f.Cessou)) {
		return 0
	}
	return mesesComDireito(p, max(ini, dezembro-11), min(fim, dezembro))
}

// avisoSemDesconto diz os anos em que o 13º entrou inteiro porque ninguém informou o que o INSS já pagou.
func avisoSemDesconto(p pedido, decimos []decimo) []string {
	var anos []string
	for _, d := range decimos {
		if p.decimosRecebidos[d.ano] == nil && !prescrita(p, dezembroDe(d.ano)) {
			anos = append(anos, strconv.Itoa(d.ano))
		}
	}
	if len(anos) == 0 {
		return nil
	}
	// o que importa vem primeiro: o resumo da tela corta o aviso em uma linha
	return []string{"13º não abatido em " + strings.Join(anos, ", ") + ": nenhum valor recebido foi informado. " +
		"Se o INSS já pagou, preencha '13º já recebido'."}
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
