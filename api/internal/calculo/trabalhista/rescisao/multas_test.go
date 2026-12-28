package rescisao

import (
	"math/big"
	"testing"
	"time"
)

// TestMulta477: devida se pagas depois de 25/03/2025 (término + 10) ou não pagas.
func TestMulta477(t *testing.T) {
	casos := []struct {
		nome, pagamento, base string
		media                 *big.Rat
		quer                  string
	}{
		{"no prazo", "25/03/2025", "", nil, ""},
		{"com atraso", "26/03/2025", "", nil, "3000.00"},
		{"não pagas", "", "", nil, "3000.00"},
		{"base remuneração", "26/03/2025", BaseMulta477Remuneracao, big.NewRat(500, 1), "3500.00"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := exemplo(t)
			e.DataPagamentoRescisorias, e.BaseMulta477, e.MediaVariaveis = time.Time{}, c.base, c.media
			if c.pagamento != "" {
				e.DataPagamentoRescisorias = data(t, c.pagamento)
			}
			conferir(t, calcular(t, contrato(t, SemJustaCausa, AvisoIndenizado), e),
				map[string]string{RubricaMulta477: c.quer})
		})
	}
}

// TestMulta467: 50% das rescisórias, com ou sem a multa do FGTS (§8 #7).
func TestMulta467(t *testing.T) {
	for _, c := range []struct {
		inclui bool
		quer   string
	}{{true, "8747.60"}, {false, "7050.00"}} {
		e := exemplo(t)
		e.Multa467, e.Multa467Inclui40 = true, c.inclui
		conferir(t, calcular(t, contrato(t, SemJustaCausa, AvisoIndenizado), e),
			map[string]string{RubricaMulta467: c.quer})
	}
}

// TestPagoNoTRCT: o pago vira linha negativa e o FGTS incide só sobre a diferença.
func TestPagoNoTRCT(t *testing.T) {
	e := exemplo(t)
	e.PagoTRCT = []PagoNoTRCT{{RubricaSaldoSalario, big.NewRat(1500, 1)}, {RubricaAvisoPrevio, big.NewRat(1000, 1)}}
	ps := calcular(t, contrato(t, SemJustaCausa, AvisoIndenizado), e)
	conferir(t, ps, map[string]string{RubricaSaldoSalario: "0.00", RubricaAvisoPrevio: "2600.00",
		RubricaFGTSRescisorio: "288.00"})
	negativas := 0
	for _, p := range ps {
		if p.Valor.Sign() < 0 {
			negativas++
		}
	}
	if negativas != 2 {
		t.Errorf("%d linhas negativas, quer 2", negativas)
	}
}

// TestPagoNoTRCTComFeriasPrescritas: admissão em 02/05/2018 e ação em 10/06/2025; o concessivo de 2018/19 acabou em
// 01/05/2020. Prescritos 6.000 + 2.000 de 1/3; cobráveis 30.000 de vencidas. O pago abate primeiro as cobráveis.
func TestPagoNoTRCTComFeriasPrescritas(t *testing.T) {
	for _, c := range []struct{ pago, cobravel, prescrito string }{
		{"30000", "0.00", "6000.00"}, {"33000", "0.00", "3000.00"}, {"1000", "29000.00", "6000.00"}, {"0", "30000.00", "6000.00"}} {
		k, e := contrato(t, SemJustaCausa, AvisoIndenizado), exemplo(t)
		k.Admissao, k.Salarios, e.Ferias = data(t, "02/05/2018"), map[string]*big.Rat{"2018-05": big.NewRat(3000, 1)}, nil
		e.PagoTRCT = []PagoNoTRCT{{RubricaFeriasVencidas, reais(t, c.pago)}}
		cobravel, prescrito := new(big.Rat), new(big.Rat)
		for _, p := range calcular(t, k, e) {
			switch {
			case p.Rubrica != RubricaFeriasVencidas:
			case k.QuinquenalVencida(p.Prescricao):
				prescrito.Add(prescrito, p.Valor)
			default:
				cobravel.Add(cobravel, p.Valor)
			}
		}
		if cobravel.FloatString(2) != c.cobravel || prescrito.FloatString(2) != c.prescrito {
			t.Errorf("pago %s: cobrável %s e prescrito %s, quer %s e %s", c.pago, cobravel.FloatString(2),
				prescrito.FloatString(2), c.cobravel, c.prescrito)
		}
	}
}

// TestAdiantamentoDoDecimo abate o 13º pago no ano da rescisão.
func TestAdiantamentoDoDecimo(t *testing.T) {
	e := exemplo(t)
	e.DecimosPagos = []DecimoPago{{2025, big.NewRat(400, 1)}}
	conferir(t, calcular(t, contrato(t, SemJustaCausa, AvisoIndenizado), e),
		map[string]string{RubricaDecimoTerceiro: "600.00", RubricaFGTSRescisorio: "456.00"})
}

// TestDiferencasFGTS: jan/2025 (22 dias) R$ 176 e fev R$ 240; os R$ 300 depositados cobrem jan e parte de fev.
func TestDiferencasFGTS(t *testing.T) {
	c := contrato(t, SemJustaCausa, AvisoTrabalhado)
	c.Admissao, c.Salarios = data(t, "10/01/2025"), map[string]*big.Rat{"2025-01": big.NewRat(3000, 1)}
	e := Entrada{FGTSDepositado: big.NewRat(300, 1), DiferencasFGTS: true,
		DataPagamentoRescisorias: data(t, "20/03/2025")}
	ps := calcular(t, c, e)
	conferir(t, ps, map[string]string{RubricaDiferencasFGTS: "116.00", RubricaFGTSRescisorio: "180.00",
		RubricaMultaFGTS: "238.40"})
	for _, p := range ps {
		if p.Rubrica == RubricaDiferencasFGTS && (p.Competencia != "2025-02" || !p.Vencimento.Equal(data(t, "20/03/2025"))) {
			t.Errorf("diferença em %s vencendo %s", p.Competencia, p.Vencimento.Format("02/01/2006"))
		}
	}
}

// TestDanoMoral vence no arbitramento e não incide nada.
func TestDanoMoral(t *testing.T) {
	e := exemplo(t)
	e.DanoMoral, e.DataArbitramento = big.NewRat(10000, 1), data(t, "05/11/2025")
	for _, p := range calcular(t, contrato(t, SemJustaCausa, AvisoIndenizado), e) {
		if p.Rubrica == RubricaDanoMoral && (!p.Vencimento.Equal(e.DataArbitramento) || p.Salarial || p.IncideFGTS) {
			t.Errorf("dano moral: %+v", p)
		}
	}
}
