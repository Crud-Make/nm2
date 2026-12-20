package previdenciario

import (
	"context"
	"math/big"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Valores esperados conferidos por um cálculo à parte (Python, decimal) sobre as mesmas séries de testdata.
func TestOpcoesDeAtualizacao(t *testing.T) {
	base := OpcoesAtualizacao{Regime: RegimePrevidenciario, Citacao: "2021-01", DataConta: "2026-06", SoAposCitacao: true, Truncar: true}
	com := func(f func(*OpcoesAtualizacao)) OpcoesAtualizacao { o := base; f(&o); return o }
	casos := []struct {
		nome        string
		competencia string
		o           OpcoesAtualizacao
		selicBaixa  bool
		esperado    linhaDoManual
	}{
		{"D1(a) padrão: INPC + taxa legal-INPC", "2020-01", base, false,
			linhaDoManual{"1.2014141994", "1201.41", "2.45", "43.89", "7.13", "29.43", "540.21", "85.66", "1856.71"}},
		{"D1(b): SELIC segue até maio/2026", "2020-01", com(func(o *OpcoesAtualizacao) { o.PosAgosto2025 = PosAgoSELIC }), false,
			linhaDoManual{"1.1531913122", "1153.19", "2.45", "54.19", "0", "28.25", "640.22", "0", "1821.66"}},
		{"D1(c): IPCA + 2% a.a. abaixo da SELIC", "2020-01", com(func(o *OpcoesAtualizacao) { o.PosAgosto2025 = PosAgoIPCAMais2 }), false,
			linhaDoManual{"1.2029860005", "1202.98", "2.45", "43.89", "1.50", "29.47", "540.92", "18.04", "1791.41"}},
		{"D1(c): IPCA + 2% passa da SELIC, vale a SELIC", "2020-01", com(func(o *OpcoesAtualizacao) { o.PosAgosto2025 = PosAgoIPCAMais2 }), true,
			linhaDoManual{"1.1531913122", "1153.19", "2.45", "44.79", "0", "28.25", "529.16", "0", "1710.60"}},
		{"D7 só após a citação (jun./2023): INPC até maio/2023", "2022-01", com(func(o *OpcoesAtualizacao) { o.Citacao = "2023-06" }), false,
			linhaDoManual{"1.1344136062", "1134.41", "0", "26.14", "7.13", "0", "296.53", "80.88", "1511.82"}},
		{"D7 desde a competência", "2022-01", com(func(o *OpcoesAtualizacao) { o.Citacao, o.SoAposCitacao = "2023-06", false }), false,
			linhaDoManual{"1.0418169013", "1041.81", "0", "43.12", "7.13", "0", "449.22", "74.28", "1565.31"}},
		{"D7 com citação em jan./2026: sem SELIC, taxa legal de jan. a maio/2026", "2022-01", com(func(o *OpcoesAtualizacao) { o.Citacao = "2026-01" }), false,
			linhaDoManual{"1.2360584187", "1236.05", "0", "0", "2.79", "0", "0", "34.48", "1270.53"}},
		{"sem citação: só INPC (Súmula 204)", "2020-01", com(func(o *OpcoesAtualizacao) { o.Citacao = "" }), false,
			linhaDoManual{"1.4358173363", "1435.81", "0", "0", "0", "0", "0", "0", "1435.81"}},
		{"D11 meio para cima", "2020-01", com(func(o *OpcoesAtualizacao) { o.Truncar = false }), false,
			linhaDoManual{"1.2014141996", "1201.41", "2.46", "43.89", "7.13", "29.55", "540.27", "85.66", "1856.89"}},
		{"13º corrige como dezembro", "2020-13", base, false,
			linhaDoManual{"1.1559846051", "1155.98", "2.45", "43.89", "7.13", "28.32", "519.78", "82.42", "1786.50"}},
		{"R3: deflação não deixa abaixo do nominal", "2022-07", com(func(o *OpcoesAtualizacao) { o.Citacao, o.DataConta = "", "2022-08" }), false,
			linhaDoManual{"1", "1000", "0", "0", "0", "0", "0", "0", "1000"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			l := novoLeitorAtualizacao(t)
			if c.selicBaixa {
				for _, m := range []string{"2025-09", "2025-10", "2025-11", "2025-12", "2026-01", "2026-02", "2026-03", "2026-04", "2026-05"} {
					l.series[motor.SerieSELIC][m] = big.NewRat(1, 10)
				}
			}
			ps, _, err := Atualizar(context.Background(), l, parcelasDeMil(c.competencia), c.o)
			if err != nil {
				t.Fatal(err)
			}
			conferirLinhas(t, ps, []linhaDoManual{c.esperado})
		})
	}
}
