package previdenciario

import (
	"context"
	"errors"
	"math/big"
	"reflect"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

var opcoesDoExemplo = OpcoesAtualizacao{Regime: RegimeCondenatoriasGerais, Citacao: "2021-01", SoAposCitacao: true, Truncar: true}

type linhaDoManual struct{ b, c, d, e, f, g, h, i, total string }

// Manual CJF 2026, item 4.2.1, Nota 6, exemplo 1, 2º caso, cálculo resumido (conta em jun./2026).
func TestExemploOficialDoManualContaJun2026(t *testing.T) {
	o := opcoesDoExemplo
	o.DataConta = "2026-06"
	ps, _, err := Atualizar(context.Background(), novoLeitorAtualizacao(t), parcelasDeMil("2020-01", "2020-02", "2022-02"), o)
	if err != nil {
		t.Fatal(err)
	}
	conferirLinhas(t, ps, []linhaDoManual{
		{"1.1896586348", "1189.65", "2.45", "43.89", "7.03", "29.14", "534.92", "83.63", "1837.34"},
		{"1.1812716064", "1181.27", "2.45", "43.89", "7.03", "28.94", "531.16", "83.04", "1824.41"},
		{"1.0417234826", "1041.72", "0", "42.39", "7.03", "0", "441.58", "73.23", "1556.53"},
	})
	conferirRat(t, "total", somaTotais(ps), "5218.28")
}

// Mesmo exemplo, 1º caso (conta em jun./2022, só SELIC depois de 2021).
func TestExemploOficialDoManualContaJun2022(t *testing.T) {
	o := opcoesDoExemplo
	o.DataConta = "2022-06"
	ps, _, err := Atualizar(context.Background(), novoLeitorAtualizacao(t), parcelasDeMil("2020-01", "2020-02", "2022-02"), o)
	if err != nil {
		t.Fatal(err)
	}
	conferirLinhas(t, ps, []linhaDoManual{
		{"1.1420100005", "1142.01", "2.45", "5.05", "0", "27.97", "59.08", "0", "1229.06"},
		{"1.1339588923", "1133.95", "2.45", "5.05", "0", "27.78", "58.66", "0", "1220.39"},
		{"1", "1000", "0", "3.55", "0", "0", "35.50", "0", "1035.50"},
	})
	conferirRat(t, "total", somaTotais(ps), "3484.95")
}

func conferirLinhas(t *testing.T, ps []ParcelaAtualizada, esperado []linhaDoManual) {
	t.Helper()
	for i, e := range esperado {
		p := ps[i]
		c := p.Competencia
		conferirRat(t, c+" B", p.Coeficiente, e.b)
		conferirRat(t, c+" C", p.Principal, e.c)
		conferirRat(t, c+" D", p.JurosAte2021Pct, e.d)
		conferirRat(t, c+" E", p.SELICPct, e.e)
		conferirRat(t, c+" F", p.TaxaLegalPct, e.f)
		conferirRat(t, c+" G", p.JurosAte2021, e.g)
		conferirRat(t, c+" H", p.JurosSELIC, e.h)
		conferirRat(t, c+" I", p.JurosTaxaLegal, e.i)
		conferirRat(t, c+" total", p.Total, e.total)
	}
}

// Manual 4.3.2, Nota 3: taxa legal com dedução do INPC, set./2025 a maio/2026 (aplicada de out./2025 a jun./2026).
func TestTaxaLegalINPCdoManual(t *testing.T) {
	o := OpcoesAtualizacao{Regime: RegimePrevidenciario, Citacao: "2025-01", DataConta: "2026-06", SoAposCitacao: true, Truncar: true}
	ps, ind, err := Atualizar(context.Background(), novoLeitorAtualizacao(t), parcelasDeMil("2025-09"), o)
	if err != nil {
		t.Fatal(err)
	}
	manual := map[string]string{
		"2025-09": "1.377047", "2025-10": "0.696308", "2025-11": "1.245359", "2025-12": "1.022396", "2026-01": "1.007812",
		"2026-02": "0.771148", "2026-03": "0.434588", "2026-04": "0.299330", "2026-05": "0.277807",
	}
	tl := valoresDoIndice(ind, serieTaxaLegalINPC)
	somaTL := new(big.Rat)
	for mes, esperado := range manual {
		if tl[mes] == "" {
			t.Fatalf("taxa legal de %s ausente", mes)
		}
		conferirRat(t, "TL "+mes, ratTeste(t, tl[mes]), esperado)
		somaTL.Add(somaTL, ratTeste(t, tl[mes]))
	}
	conferirRat(t, "soma das TL", somaTL, "7.131795")
	conferirRat(t, "F", ps[0].TaxaLegalPct, "7.13")
}

// Juros da poupança de 2021 (citação em jan./2021: exclui jan., inclui dez.; Manual 4.3.1.1, Nota 5a: dez. = 0,4412%).
func TestJurosDaPoupanca2021(t *testing.T) {
	o := OpcoesAtualizacao{Regime: RegimePrevidenciario, Citacao: "2021-01", DataConta: "2021-12", SoAposCitacao: true, Truncar: true}
	ps, ind, err := Atualizar(context.Background(), novoLeitorAtualizacao(t), parcelasDeMil("2020-01"), o)
	if err != nil {
		t.Fatal(err)
	}
	jp := valoresDoIndice(ind, serieJurosPoupanca)
	conferirRat(t, "juros dez./2021", ratTeste(t, jp["2021-12"]), "0.4412")
	somaJP := new(big.Rat)
	for _, v := range jp {
		somaJP.Add(somaJP, ratTeste(t, v))
	}
	if len(jp) != 11 {
		t.Fatalf("meses de juros = %d, esperado 11 (fev. a dez.)", len(jp))
	}
	// SGS 196 de jan. a nov./2021 somada (0,1159×3 + 0,1590×2 + 0,2019 + 0,2446×2 + 0,3012 + 0,3575 + 0,4412).
	conferirRat(t, "soma fev.–dez./2021", somaJP, "2.4567")
	conferirRat(t, "D", ps[0].JurosAte2021Pct, "2.45")
}

func TestFaltaDeIndiceJuntaTodosOsMeses(t *testing.T) {
	l := novoLeitorAtualizacao(t)
	l.tirar(motor.SerieIPCAE, "2020-05", "2021-03")
	l.tirar(motor.SerieSELIC, "2023-07")
	l.tirar(motor.SerieTaxaLegal, "2026-01")
	o := opcoesDoExemplo
	o.DataConta = "2026-06"
	_, _, err := Atualizar(context.Background(), l, parcelasDeMil("2020-01", "2022-02"), o)
	var ei *motor.ErroDeIndices
	if !errors.As(err, &ei) {
		t.Fatalf("erro = %v, esperado ErroDeIndices", err)
	}
	esperado := []motor.Faltando{
		{Serie: motor.SerieIPCAE, Meses: []string{"2020-05", "2021-03"}},
		{Serie: motor.SerieSELIC, Meses: []string{"2023-07"}},
		{Serie: motor.SerieTaxaLegal, Meses: []string{"2026-01"}},
	}
	if !reflect.DeepEqual(ei.Faltando, esperado) {
		t.Fatalf("faltando = %+v, esperado %+v", ei.Faltando, esperado)
	}
}

func TestOpcaoInvalidaDevolveErroDeCampo(t *testing.T) {
	casos := map[string]struct {
		o     OpcoesAtualizacao
		ps    []Parcela
		campo string
	}{
		"regime vazio":                         {OpcoesAtualizacao{DataConta: "2026-06"}, parcelasDeMil("2020-01"), "regime"},
		"pós-agosto desconhecido":              {OpcoesAtualizacao{Regime: RegimePrevidenciario, PosAgosto2025: "x", DataConta: "2026-06"}, parcelasDeMil("2020-01"), "posAgosto2025"},
		"conta sem mês":                        {OpcoesAtualizacao{Regime: RegimePrevidenciario, DataConta: "2026"}, parcelasDeMil("2020-01"), "dataConta"},
		"citação inválida":                     {OpcoesAtualizacao{Regime: RegimePrevidenciario, DataConta: "2026-06", Citacao: "2021-13"}, parcelasDeMil("2020-01"), "citacao"},
		"DIB antes de set./2006":               {OpcoesAtualizacao{Regime: RegimePrevidenciario, DataConta: "2026-06"}, parcelasDeMil("2006-08"), "parcelas[0].competencia"},
		"parcela depois da conta":              {OpcoesAtualizacao{Regime: RegimePrevidenciario, DataConta: "2026-06"}, parcelasDeMil("2026-07"), "parcelas[0].competencia"},
		"valor negativo":                       {OpcoesAtualizacao{Regime: RegimePrevidenciario, DataConta: "2026-06"}, []Parcela{{Competencia: "2020-01", Valor: big.NewRat(-1, 1)}}, "parcelas[0].valor"},
		"juros SELIC antes de 2009 nas gerais": {OpcoesAtualizacao{Regime: RegimeCondenatoriasGerais, DataConta: "2026-06", Citacao: "2009-01"}, parcelasDeMil("2009-01"), "citacao"},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			_, _, err := Atualizar(context.Background(), novoLeitorAtualizacao(t), c.ps, c.o)
			var ec *motor.ErroDeCampo
			if !errors.As(err, &ec) || ec.Campo != c.campo {
				t.Fatalf("erro = %v, esperado ErroDeCampo em %s", err, c.campo)
			}
		})
	}
}
