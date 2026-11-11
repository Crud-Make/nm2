package calculo

import (
	"errors"
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// seriesFixas tem todo mês de 1990 a 2030 com o mesmo valor por série; os casos trocam só o mês que importa.
func seriesFixas(inpc, selic, poupanca, minimo string) Series {
	s := Series{indiceINPC: {}, indiceSELIC: {}, indicePoupanca: {}, indiceSalarioMinimo: {}}
	de := competenciaDe(diaISO("1990-01-01"))
	for m := de; m <= competenciaDe(diaISO("2030-12-01")); m++ {
		s[indiceINPC][m], s[indiceSELIC][m], s[indicePoupanca][m], s[indiceSalarioMinimo][m] = dec(inpc), dec(selic), dec(poupanca), dec(minimo)
	}
	return s
}

// dec é o decimal exato do texto, como o numeric do banco.
func dec(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic(s)
	}
	return r
}

func cm(s string) competencia { return competenciaDe(diaISO(s + "-01")) }

func atrasados(dib, final string) EntradaAtrasados {
	return EntradaAtrasados{DIB: diaISO(dib), RMICentavos: 100000, DataFinal: diaISO(final),
		DataAjuizamento: diaISO(final), SalarioMinimoCentavos: 141200}
}

func citado(e EntradaAtrasados, data string) EntradaAtrasados {
	d := diaISO(data)
	e.DataCitacao = &d
	return e
}

func calcular(t *testing.T, e EntradaAtrasados, s Series) ResultadoAtrasados {
	t.Helper()
	r, err := CalcularAtrasados(e, s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func parcelaDe(t *testing.T, r ResultadoAtrasados, comp string) Parcela {
	t.Helper()
	i := slices.IndexFunc(r.Parcelas, func(p Parcela) bool { return p.Competencia == comp })
	if i < 0 {
		t.Fatalf("sem a parcela %s: %v", comp, r.Parcelas)
	}
	return r.Parcelas[i]
}

func TestCentavosMeioParaCima(t *testing.T) {
	for x, quero := range map[string]int64{"0.5": 1, "2.5": 3, "1.4999": 1, "100.4999999999": 100, "100.5": 101,
		"112682.50301": 112683, "58333.9166": 58334, "50000.5": 50001, "0": 0} {
		if got := centavos(dec(x)); got != quero {
			t.Errorf("centavos(%v) = %d, quero %d", x, got, quero)
		}
	}
}

// Uma linha por regra: o valor esperado vem da conta à mão no comentário.
func TestCalcularAtrasados_Regras(t *testing.T) {
	zero := seriesFixas("0", "0", "0.5", "1412")
	inpc1 := seriesFixas("1", "0", "0.5", "1412")
	piso := seriesFixas("1", "0", "0.5", "1302")
	for m := cm("2024-01"); m <= cm("2024-12"); m++ {
		piso[indiceSalarioMinimo][m] = dec("1412")
	}
	selic1 := seriesFixas("0", "1", "0.5", "1412")
	misto := seriesFixas("0.5", "1", "0.5", "1412")
	jurosSelic := seriesFixas("0", "10", "0.5", "1412")
	poup := seriesFixas("0", "0", "0.6", "1412")
	pisoE := atrasados("2023-11-10", "2024-01-31")
	pisoE.NoSalarioMinimo, pisoE.RMICentavos = true, 130200
	casos := []struct {
		nome                  string
		e                     EntradaAtrasados
		s                     Series
		comp                  string
		original, corr, juros int64
		prescrita             bool
	}{
		// A2: 1000,00 × 1,01^12 = 1126,8250 → 1126,83 em janeiro; dez/2023 ainda é a RMI.
		{"A2 reajuste de janeiro pelo INPC", atrasados("2023-11-10", "2024-01-31"), inpc1, "2024-01", 112683, 0, 0, false},
		{"A2 antes do primeiro janeiro vale a RMI", atrasados("2023-11-10", "2024-01-31"), inpc1, "2023-12", 100000, 0, 0, false},
		// A3: 1302,00 × 1412/1302 = 1412,00.
		{"A3 piso pelo salário mínimo", pisoE, piso, "2024-01", 141200, 0, 0, false},
		// A10: venc 01/02/2022, SELIC de mar e abr: 1,01² = 1,0201 → 20,10 de correção, sem juros.
		{"A10 depois da EC 113 só SELIC", citado(atrasados("2022-01-05", "2022-04-30"), "2022-01-10"), selic1, "2022-01", 100000, 2010, 0, false},
		// A11: venc 01/10/2021, INPC de nov (1,005) e SELIC de dez e jan (1,0201): 1025,2005 → 25,20.
		{"A11 INPC até nov/2021 e SELIC depois", atrasados("2021-09-05", "2022-01-15"), misto, "2021-09", 100000, 2520, 0, false},
		// A12: sem citação, juros zero.
		{"A12 sem citação sem juros", atrasados("2021-04-05", "2022-01-15"), zero, "2021-04", 100000, 0, 0, false},
		// A13 + item 8: citação 15/06/2021, jun a dez/2021 = 7 × 0,5% = 3,5% sobre 1000,00 (sem a SELIC de 10%).
		{"A13 base dos juros sem a SELIC", citado(atrasados("2021-04-05", "2022-01-15"), "2021-06-15"), jurosSelic, "2021-04", 100000, 21000, 3500, false},
		// A13: mai e jun/2009 a 1%, jul e ago a 0,5% = 3%.
		{"A13 1% antes de 30/06/2009", citado(atrasados("2009-04-05", "2009-08-20"), "2009-05-10"), zero, "2009-04", 100000, 0, 3000, false},
		// A13: mai/2012 ainda 0,5% fixo, jun/2012 a série (0,6%) = 1,1%.
		{"A13 poupança variável desde 04/05/2012", citado(atrasados("2012-04-05", "2012-06-30"), "2012-05-02"), poup, "2012-04", 100000, 0, 1100, false},
	}
	for _, c := range casos {
		p := parcelaDe(t, calcular(t, c.e, c.s), c.comp)
		if p.ValorOriginalCentavos != c.original || p.CorrecaoCentavos != c.corr || p.JurosCentavos != c.juros || p.Prescrita != c.prescrita {
			t.Errorf("%s: %+v; quero original %d, correção %d, juros %d", c.nome, p, c.original, c.corr, c.juros)
		}
		if p.ValorAtualizadoCentavos != p.ValorOriginalCentavos+p.CorrecaoCentavos+p.JurosCentavos {
			t.Errorf("%s: atualizado não soma a linha: %+v", c.nome, p)
		}
	}
}

// A1, A5, A6, A7: competências, vencimento, prescrição e 13º.
func TestCalcularAtrasados_ParcelasPrescricaoEDecimoTerceiro(t *testing.T) {
	e := atrasados("2019-05-20", "2020-01-10")
	e.DataAjuizamento, e.IncluirDecimoTerceiro = diaISO("2024-07-01"), true
	r := calcular(t, e, seriesFixas("0", "0", "0.5", "1412"))
	var comps []string
	for _, p := range r.Parcelas {
		comps = append(comps, p.Competencia)
	}
	quero := []string{"2019-05", "2019-06", "2019-07", "2019-08", "2019-09", "2019-10", "2019-11", "2019-12", "2019-13", "2020-01"}
	if !slices.Equal(comps, quero) {
		t.Fatalf("A1 competências = %v", comps)
	}
	// A6: corte 01/07/2019; mai vence 01/06 (prescrita), jun vence 01/07 (não).
	if !parcelaDe(t, r, "2019-05").Prescrita || parcelaDe(t, r, "2019-06").Prescrita || r.QuantasPrescritas != 1 {
		t.Errorf("A6 prescrição errada: %+v", r.Parcelas[:2])
	}
	if r.ValorPrescritoCentavos != 100000 || r.SomaOriginalCentavos != 100000*8+66667 {
		t.Errorf("A14 somas: prescrito %d, original %d", r.ValorPrescritoCentavos, r.SomaOriginalCentavos)
	}
	// A7: DIB em maio = 8/12 de 1000,00 = 666,666… → 666,67.
	if p := parcelaDe(t, r, "2019-13"); p.ValorOriginalCentavos != 66667 || p.Descricao != "13º de 2019 (8/12)" {
		t.Errorf("A7 13º = %+v", p)
	}
}

// Item 7, x,5 exato: DIB em julho = 6/12 de 1000,01 = 500,005 → 500,01 (meio para cima, sem float no caminho).
func TestCalcularAtrasados_MeioCentavoExato(t *testing.T) {
	e := atrasados("2023-07-10", "2023-12-31")
	e.RMICentavos, e.IncluirDecimoTerceiro = 100001, true
	if p := parcelaDe(t, calcular(t, e, seriesFixas("0", "0", "0.5", "1412")), "2023-13"); p.ValorOriginalCentavos != 50001 {
		t.Errorf("13º de 6/12 de 1000,01 = %d, quero 50001", p.ValorOriginalCentavos)
	}
}

// A14, A15: devido, já recebido nominal e enquadramento.
func TestCalcularAtrasados_TotaisERPV(t *testing.T) {
	s := seriesFixas("0", "0", "0.5", "1412")
	e := atrasados("2024-01-10", "2024-03-31")
	e.JaRecebidoCentavos = 50000
	r := calcular(t, e, s)
	if r.TotalBrutoCentavos != 300000 || r.TotalDevidoCentavos != 250000 || r.TetoRPVCentavos != 8472000 || r.Enquadramento != "rpv" {
		t.Errorf("A14/A15: %+v", r)
	}
	e.JaRecebidoCentavos = 999999
	if r := calcular(t, e, s); r.TotalDevidoCentavos != 0 {
		t.Errorf("A14 devido negativo: %d", r.TotalDevidoCentavos)
	}
	e.JaRecebidoCentavos, e.SalarioMinimoCentavos = 0, 4000
	if r := calcular(t, e, s); r.Enquadramento != "precatorio" || !slices.Contains(r.Avisos, avisoPrecatorio) {
		t.Errorf("A15 precatório: %+v", r)
	}
	// Item 12: sem mínimo informado, o último da série (1412,00).
	e.SalarioMinimoCentavos = 0
	if r := calcular(t, e, s); r.TetoRPVCentavos != 8472000 || !slices.Contains(r.Avisos, avisoSemCitacao) || r.IndicesAte != "2024-03" {
		t.Errorf("item 12: teto %d, avisos %v, indicesAte %s", r.TetoRPVCentavos, r.Avisos, r.IndicesAte)
	}
}

// Item 5: mês sem índice é 422 com todos os faltantes, nunca 0%.
func TestCalcularAtrasados_IndiceFaltando(t *testing.T) {
	s := seriesFixas("0.5", "1", "0.5", "1412")
	delete(s[indiceINPC], cm("2021-11"))
	delete(s[indiceSELIC], cm("2022-01"))
	_, err := CalcularAtrasados(atrasados("2021-09-05", "2022-01-15"), s)
	falta, ok := errors.AsType[*ErroDeIndices](err)
	if !ok {
		t.Fatalf("erro = %v", err)
	}
	quero := []Faltando{{indiceINPC, []string{"2021-11"}}, {indiceSELIC, []string{"2022-01"}}}
	if len(falta.Faltando) != 2 || !slices.Equal(falta.Faltando[0].Meses, quero[0].Meses) || !slices.Equal(falta.Faltando[1].Meses, quero[1].Meses) {
		t.Errorf("faltando = %+v", falta.Faltando)
	}
	if _, err := CalcularAtrasados(EntradaAtrasados{DIB: diaISO("2024-01-01"), RMICentavos: 1, DataFinal: diaISO("2024-02-01"), DataAjuizamento: diaISO("2024-03-01")}, Series{}); !errors.Is(err, ErrSemIndices) {
		t.Errorf("sem série do mínimo: %v", err)
	}
}

// A18: validações com o campo.
func TestCalcularAtrasados_Invalido(t *testing.T) {
	base := atrasados("2024-01-10", "2024-03-31")
	casos := map[string]func(*EntradaAtrasados){
		"dib":                func(e *EntradaAtrasados) { e.DIB = time.Time{} },
		"dataFinal":          func(e *EntradaAtrasados) { e.DataFinal = diaISO("2023-12-31") },
		"dataAjuizamento":    func(e *EntradaAtrasados) { e.DataAjuizamento = time.Time{} },
		"rmiCentavos":        func(e *EntradaAtrasados) { e.RMICentavos = 0 },
		"jaRecebidoCentavos": func(e *EntradaAtrasados) { e.JaRecebidoCentavos = -1 },
	}
	for campo, mudar := range casos {
		e := base
		mudar(&e)
		_, err := CalcularAtrasados(e, Series{})
		if c, ok := errors.AsType[*ErroDeCampo](err); !ok || c.Campo != campo {
			t.Errorf("%s: %v", campo, err)
		}
	}
}

// O numeric do banco vira racional exato, sem float no caminho.
func TestExato(t *testing.T) {
	for _, c := range []struct {
		n     pgtype.Numeric
		quero string
	}{
		{pgtype.Numeric{Int: big.NewInt(12345), Exp: -4, Valid: true}, "1.2345"},
		{pgtype.Numeric{Int: big.NewInt(1412), Exp: 2, Valid: true}, "141200"},
		{pgtype.Numeric{Int: big.NewInt(-3), Exp: -1, Valid: true}, "-0.3"},
	} {
		got, err := exato(c.n)
		if err != nil || got.Cmp(dec(c.quero)) != 0 {
			t.Errorf("exato(%v) = %v, %v; quero %s", c.n, got, err, c.quero)
		}
	}
	if _, err := exato(pgtype.Numeric{NaN: true, Valid: true}); err == nil {
		t.Error("NaN precisa dar erro")
	}
}

// Planilha de 49 anos com índice de 6 casas: a conta exata precisa caber no tempo de uma requisição.
func TestCalcularAtrasados_PeriodoLongo(t *testing.T) {
	inicio := time.Now()
	e := citado(atrasados("1990-01-10", "2038-12-31"), "2000-01-10")
	e.IncluirDecimoTerceiro = true
	s := seriesFixas("0.412345", "0.871234", "0.512345", "1412")
	for m := cm("2031-01"); m <= cm("2038-12"); m++ {
		for _, serie := range seriesDoCalculo {
			s[serie][m] = dec("0.334455")
		}
	}
	calcular(t, e, s)
	if d := time.Since(inicio); d > 3*time.Second {
		t.Errorf("planilha longa levou %v", d)
	}
}

// Itens 8 e 9 da spec 035 (juros), números fechados à mão no comentário de cada linha.
func TestJuros_Itens8e9(t *testing.T) {
	zero := seriesFixas("0", "0", "0.5", "1412")
	misto := seriesFixas("0.5", "1", "0.5", "1412")
	casos := []struct {
		nome        string
		e           EntradaAtrasados
		s           Series
		corr, juros int64
	}{
		// Item 8: parcela 09/2021 vence 01/10/2021. INPC de nov = 1,005 → base 1005,00; SELIC dez e jan = 1,0201
		// → corrigido 1025,2005 (correção 25,20). Citação 20/09: juros de out, nov e dez/2021 = 3 × 0,5% = 1,5%
		// sobre 1005,00 = 15,075 → 15,08. Com a base do NM ONE (1025,2005) daria 15,38.
		{"item 8 base corrigida até 30/11/2021", citado(atrasados("2021-09-05", "2022-01-15"), "2021-09-20"), misto, 2520, 1508},
		// Item 9: parcela 04/2021, citação 30/06/2021 conta junho inteiro: jun a dez = 7 × 0,5% = 3,5% de 1000,00 = 35,00.
		{"item 9 mês da citação inteiro", citado(atrasados("2021-04-05", "2022-01-15"), "2021-06-30"), zero, 0, 3500},
		// Item 9, contraprova: citação 01/07/2021, jul a dez = 6 × 0,5% = 3% = 30,00.
		{"item 9 citação no mês seguinte", citado(atrasados("2021-04-05", "2022-01-15"), "2021-07-01"), zero, 0, 3000},
	}
	for _, c := range casos {
		comp := c.e.DIB.Format("2006-01")
		p := parcelaDe(t, calcular(t, c.e, c.s), comp)
		if p.CorrecaoCentavos != c.corr || p.JurosCentavos != c.juros {
			t.Errorf("%s: correção %d, juros %d; quero %d e %d", c.nome, p.CorrecaoCentavos, p.JurosCentavos, c.corr, c.juros)
		}
	}
}
