package liquidacao

import (
	"math/big"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

func salarial(competencia, vencimento, valor string) verba.Parcela {
	p := parcela("saldo_salario", competencia, vencimento, valor)
	p.Salarial, p.Tributavel = true, true
	return p
}

func tributavel(competencia, vencimento, valor string) verba.Parcela {
	p := parcela("horas_extras_50", competencia, vencimento, valor)
	p.Tributavel = true
	return p
}

func TestINSSProgressivo2026(t *testing.T) {
	k := contrato("2026-04-01", "2026-04-01")
	k.Salarios = map[string]*big.Rat{"2026-01": rat("2000")}
	fgts := salarial("2026-03", "2026-04-01", "500")
	fgts.Rubrica = "fgts_depositos"
	ps := []verba.Parcela{
		salarial("2026-03", "2026-04-01", "1000"), // base 3000: 248,5998 − 155,685 já retidos sobre 2000
		salarial("2026-02", "2026-04-01", "9000"), // base no teto 8475,55: 988,0914 − 155,685
		salarial("2026-13", "2026-04-01", "1000"), // 13º à parte, sem salário já pago: 7,5%
		fgts, // FGTS nunca sofre INSS
		parcela("aviso_previo", "2026-03", "2026-04-01", "3000"),
	}
	o := padroes()
	o.IRRF = IRRFSem
	r := liquidar(t, leitorZero, k, ps, o)
	if !r.Totais.INSSAplicou || len(r.INSS) != 3 {
		t.Fatalf("INSS = %+v, avisos %v", r.INSS, r.Avisos)
	}
	igual(t, "INSS fev.", r.INSS[0].Desconto, "832.41")
	igual(t, "INSS mar.", r.INSS[1].Desconto, "92.91")
	igual(t, "INSS 13º", r.INSS[2].Desconto, "75.00")
	igual(t, "INSS total", r.Totais.INSS, "1000.32")
	igual(t, "INSS da parcela", r.Parcelas[0].INSS, "92.91")
	igual(t, "INSS do FGTS", r.Parcelas[3].INSS, "0")
	igual(t, "bruto", r.Totais.Bruto, "14500")
	igual(t, "líquido", r.Totais.Liquido, "13499.68")
	igual(t, "honorários 10% do bruto", r.Totais.Honorarios, "1450.00")
	igual(t, "patronal", r.Patronal, "2200.00") // 20% de 11.000 salariais
}

func TestINSSAtualizadoEAliquotaUnica2020(t *testing.T) {
	o := padroes()
	o.IRRF = IRRFSem
	// IPCA 0,5% de fev./2026 e taxa legal 0,4%: total 1009,02; 75,00 × 1009,02/1000 = 75,6765
	r := liquidar(t, baseFalsa, contrato("2026-02-01", "2026-03-01"), []verba.Parcela{salarial("2026-01", "2026-02-01", "1000")}, o)
	igual(t, "INSS atualizado", r.Totais.INSS, "75.68")
	// jan. e fev./2020: a alíquota da faixa vale sobre o total (Portaria SEPRT 914/2020)
	r = liquidar(t, leitorZero, contrato("2020-03-01", "2020-03-01"), []verba.Parcela{salarial("2020-02", "2020-03-01", "2000")}, o)
	igual(t, "INSS fev./2020", r.Totais.INSS, "180.00")
}

func TestINSSSemTabelaRecusa(t *testing.T) {
	o := padroes()
	o.IRRF = IRRFSem
	ps := []verba.Parcela{salarial("2019-12", "2020-01-01", "1000"), salarial("2020-03", "2020-04-01", "1000")}
	r := liquidar(t, leitorZero, contrato("2020-04-01", "2020-04-01"), ps, o)
	if r.Totais.INSSAplicou || len(r.INSS) != 0 || !strings.Contains(strings.Join(r.Avisos, "|"), "2019-12") {
		t.Errorf("quero o INSS recusado com aviso de 2019-12: %+v %v", r.INSS, r.Avisos)
	}
	igual(t, "INSS", r.Totais.INSS, "0")
}
