package liquidacao

import (
	"context"
	"errors"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// baseFalsa: IPCA-E 1% até ago./2024 e 0,6% depois; IPCA 0,5%; TR 0,1%; SELIC 1%; taxa legal 0,4%; INPC 1%.
var baseFalsa = leitorFalso{
	motor.SerieIPCAE:     mesclar(todos("1", "2015-01", "2024-08"), todos("0.6", "2024-09", "2026-12")),
	motor.SerieIPCA:      todos("0.5", "2015-01", "2026-12"),
	motor.SerieTR:        todos("0.1", "2015-01", "2026-12"),
	motor.SerieSELIC:     todos("1", "2015-01", "2026-12"),
	motor.SerieTaxaLegal: todos("0.4", "2024-08", "2026-12"),
	motor.SerieINPC:      todos("1", "2015-01", "2026-12"),
}

func mesclar(a, b map[string]string) map[string]string {
	for k, v := range b {
		a[k] = v
	}
	return a
}

// casosDeFase cobrem cada fase do regime TST_SDI1_713 (cenário 26) com 1.000,00 nominais.
var casosDeFase = []struct {
	nome, vencimento, ajuizamento, calculo, pre string
	corrigido, juros                            string
}{
	// IPCA-E 1,01³ = 1,030301; TR 0,3% sobre o corrigido = 3,090903
	{"pré-judicial até ago./2024", "2020-01-01", "2020-04-01", "2020-04-01", "", "1030.30", "3.09"},
	// só SELIC: 1% + 1% + 1% × 15/31 = 2,483871%
	{"ajuizamento até ago./2024", "2021-01-01", "2021-01-01", "2021-03-16", "", "1000.00", "24.84"},
	// IPCA 1,005³ = 1,015075375; taxa legal 1,2% sobre o corrigido = 12,1809
	{"a partir de 30/08/2024", "2024-09-01", "2024-09-01", "2024-12-01", "", "1015.08", "12.18"},
	// SELIC 15/31 de agosto e taxa legal 0,4 × 2/31: 1000 × 15,8/31 % = 5,0968
	{"ajuizamento no meio de ago./2024", "2024-08-15", "2024-08-15", "2024-09-01", "", "1000.00", "5.10"},
	// pré-judicial depois de 30/08/2024, as três opções (§5.2): TR 0,3% ou taxa legal 1,2% sobre o corrigido
	{"pré IPCA_TR (padrão)", "2024-09-01", "2024-12-01", "2024-12-01", "", "1015.08", "3.05"},
	{"pré IPCAE_TR", "2024-09-01", "2024-12-01", "2024-12-01", PreIPCAETR, "1018.11", "3.05"},
	{"pré IPCA_TAXALEGAL", "2024-09-01", "2024-12-01", "2024-12-01", PreIPCATaxaLegal, "1015.08", "12.18"},
	// 1,01⁸ × 1,005² = 1,093712; TR 10 × 0,1% = 1% sobre o corrigido
	{"pré-judicial atravessando a lei", "2024-01-01", "2024-11-01", "2024-11-01", "", "1093.71", "10.94"},
	// IPCA-E fev. e mar./2024 (1,0201); TR 0,2% = 2,0402; SELIC de abr. a 29/08 = 4 + 29/31 % sobre 1020,10
	// = 50,3468; IPCA de set. (1,005) corrige os juros (52,6489); taxa legal 0,4 × 2/31 + 0,4 sobre 1025,2005 = 4,3654
	{"as três fases", "2024-02-01", "2024-04-01", "2024-10-01", "", "1025.20", "57.01"},
}

func TestFasesDoRegime(t *testing.T) {
	for _, c := range casosDeFase {
		t.Run(c.nome, func(t *testing.T) {
			o := padroes()
			o.PrePosLei = c.pre
			r := liquidar(t, baseFalsa, contrato(c.ajuizamento, c.calculo),
				[]verba.Parcela{parcela("saldo_salario", c.vencimento[:7], c.vencimento, "1000")}, o)
			p := r.Parcelas[0]
			igual(t, "corrigido", p.Corrigido, c.corrigido)
			igual(t, "juros", p.Juros, c.juros)
			igual(t, "total", p.Total, rat(c.corrigido).Add(rat(c.corrigido), rat(c.juros)).FloatString(2))
		})
	}
}

func TestTitulo(t *testing.T) {
	o := padroes()
	o.Regime, o.Titulo = RegimeTitulo, IndicesDoTitulo{Correcao: IndiceINPC, Juros: JurosUm}
	r := liquidar(t, baseFalsa, contrato("2021-02-01", "2021-03-01"),
		[]verba.Parcela{parcela("saldo_salario", "2020-12", "2021-01-01", "1000")}, o)
	igual(t, "corrigido", r.Parcelas[0].Corrigido, "1020.10")
	igual(t, "juros", r.Parcelas[0].Juros, "10.20") // 1% de fevereiro, só desde o ajuizamento
	if !r.Criterios[0].PorForcaDoTitulo {
		t.Errorf("critério do título sem a marca: %+v", r.Criterios[0])
	}
}

func TestDanoMoralJurosDesdeOAjuizamento(t *testing.T) {
	r := liquidar(t, baseFalsa, contrato("2021-01-01", "2021-03-01"),
		[]verba.Parcela{parcela(rubricaDanoMoral, "2021-03", "2021-03-01", "1000")}, padroes())
	igual(t, "corrigido", r.Parcelas[0].Corrigido, "1000")
	igual(t, "juros", r.Parcelas[0].Juros, "20.00") // SELIC de janeiro e fevereiro
}

func TestMesCheio(t *testing.T) {
	o := padroes()
	o.ProRata = ProRataMesCheio
	r := liquidar(t, baseFalsa, contrato("2021-01-01", "2021-03-16"),
		[]verba.Parcela{parcela("saldo_salario", "2020-12", "2021-01-01", "1000")}, o)
	igual(t, "juros", r.Parcelas[0].Juros, "30.00") // jan., fev. e mar. inteiros
}

func TestIndiceFaltando(t *testing.T) {
	casos := []struct{ nome, hoje, calculo, serie, mes string }{
		// a SELIC do mês corrente é parcial no SGS: conta como não publicada mesmo vinda no Leitor
		{"SELIC do mês corrente", "2024-06-10", "2024-06-10", motor.SerieSELIC, "2024-06"},
		{"IPCA não publicado", "2027-02-10", "2027-02-01", motor.SerieIPCA, "2027-01"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			o := padroes()
			o.Hoje = dia(c.hoje)
			_, err := Liquidar(context.Background(), baseFalsa, contrato("2024-05-01", c.calculo),
				[]verba.Parcela{parcela("saldo_salario", "2024-04", "2024-05-01", "1000")}, o)
			var e *motor.ErroDeIndices
			if !errors.As(err, &e) {
				t.Fatalf("erro = %v, quero ErroDeIndices", err)
			}
			achou := false
			for _, f := range e.Faltando {
				achou = achou || (f.Serie == c.serie && f.Meses[len(f.Meses)-1] == c.mes)
			}
			if !achou {
				t.Errorf("faltando = %+v, quero %s %s", e.Faltando, c.serie, c.mes)
			}
		})
	}
}

func TestOpcaoInvalida(t *testing.T) {
	o := padroes()
	o.HonorariosPercentual = rat("20")
	_, err := Liquidar(context.Background(), baseFalsa, contrato("2024-05-01", "2024-05-01"), nil, o)
	var e *motor.ErroDeCampo
	if !errors.As(err, &e) || e.Campo != "honorariosPercentual" {
		t.Errorf("erro = %v, quero ErroDeCampo honorariosPercentual", err)
	}
}

func TestTaxaLegalSubstituta(t *testing.T) {
	l := leitorFalso{
		motor.SerieIPCA: todos("0.5", "2024-08", "2024-11"), motor.SerieSELIC: todos("1", "2024-08", "2024-11"),
		motor.SerieTaxaLegal: todos("0.4", "2024-08", "2024-09"), motor.SerieIPCA15: todos("0.45", "2024-08", "2024-11"),
	}
	r := liquidar(t, l, contrato("2024-09-01", "2024-11-01"), []verba.Parcela{parcela("saldo_salario", "2024-08", "2024-09-01", "1000")}, padroes())
	// out./2024 sem SGS 29543: SELIC − IPCA-15 de set. = 0,55; 1010,025 × 0,95% = 9,5952
	igual(t, "corrigido", r.Parcelas[0].Corrigido, "1010.03")
	igual(t, "juros", r.Parcelas[0].Juros, "9.60")
	usou := false
	for _, i := range r.Indices {
		usou = usou || i.Serie == motor.SerieIPCA15
	}
	if !usou {
		t.Error("o IPCA-15 usado na taxa substituta precisa aparecer nos índices")
	}
}

func TestDanoMoralArbitradoDepoisDaLei(t *testing.T) {
	// ajuizamento em 01/07/2024, arbitramento em 01/10/2024: SELIC de jul. a 29/08 (1 + 29/31) e, depois, IPCA de set.
	// (1,005) sobre tudo e taxa legal 0,4 × 2/31 + 0,4 sobre 1005
	r := liquidar(t, baseFalsa, contrato("2024-07-01", "2024-10-01"),
		[]verba.Parcela{parcela(rubricaDanoMoral, "2024-10", "2024-10-01", "1000")}, padroes())
	igual(t, "corrigido", r.Parcelas[0].Corrigido, "1005.00")
	igual(t, "juros", r.Parcelas[0].Juros, "23.73") // 19,3548 × 1,005 + 4,2794
}
