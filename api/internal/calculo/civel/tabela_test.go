package civel

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// leitorFalso devolve, de cada série, os meses pedidos que estiverem no mapa.
type leitorFalso map[string]map[string]string

func (l leitorFalso) Serie(_ context.Context, nome, de, ate string) (map[string]*big.Rat, error) {
	out := map[string]*big.Rat{}
	for m, v := range l[nome] {
		if m >= de && m <= ate {
			out[m], _ = new(big.Rat).SetString(v)
		}
	}
	return out, nil
}

// constante preenche a série com o mesmo valor de de até ate (AAAA-MM).
func constante(v string, de, ate time.Time) map[string]string {
	out := map[string]string{}
	for m := mesDe(de); m <= mesDe(ate); m++ {
		out[m.String()] = v
	}
	return out
}

func data(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

func rat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic(s)
	}
	return r
}

func atualizar(t *testing.T, l motor.Leitor, c Criterios, s Saldo, ate time.Time) Atualizado {
	t.Helper()
	tab, err := Carregar(context.Background(), l, antes(s.InicioCorrecao, depois(s.InicioJuros, s.InicioCorrecao)), ate, c)
	if err != nil {
		t.Fatalf("Carregar: %v", err)
	}
	a, err := tab.Atualizar(s, ate)
	if err != nil {
		t.Fatalf("Atualizar: %v", err)
	}
	return a
}

func conferir(t *testing.T, nome string, got *big.Rat, want string) {
	t.Helper()
	if got.Cmp(rat(want)) != 0 {
		t.Errorf("%s = %s, quer %s", nome, got.FloatString(8), want)
	}
}

func TestAtualizarCasos(t *testing.T) {
	selic := constante("0.5", data("2019-01-01"), data("2024-08-01"))
	selic["2024-08"] = "0.87"
	l := leitorFalso{
		motor.SerieINPC:      constante("1", data("2019-01-01"), data("2024-08-01")),
		motor.SerieSELIC:     selic,
		motor.SerieIPCA:      {"2024-09": "0.44", "2024-10": "0.50", "2024-11": "0.40", "2024-12": "0.50"},
		motor.SerieTaxaLegal: {"2024-08": "0.605306", "2024-09": "0.676227", "2024-10": "0.40", "2024-11": "0.45", "2024-12": "0.40"},
	}
	casos := []struct {
		nome                      string
		corr, juros, ate          string
		fator, pct, corrigido, jr string
		total                     string
	}{
		// exemplo de A.7: o fator exato é 1,0140651 (a pesquisa escreve 1,014070, conta errada)
		{"A.7", "2024-10-01", "2024-10-01", "2025-01-01", "1.0140651", "1.25", "10140.65", "126.76", "10267.41"},
		// Tema 1.368: com juros correndo antes de 30/08/2024, só SELIC; 17/31 + 11 meses + 14/31 = 12 meses de 0,5%
		{"Tema 1.368", "2020-01-15", "2020-01-15", "2021-01-15", "1", "6", "10000", "600", "10600"},
		// INPC jan.–mar. antes dos juros; SELIC de abr. a jun.
		{"correção antes dos juros", "2020-01-01", "2020-04-01", "2020-07-01", "1.030301", "1.5", "10303.01", "154.55", "10457.56"},
		// agosto/2024: SELIC 0,87 × 29/31 + taxa legal 0,605306 × 2/31; setembro não entra na correção (mês de ate)
		{"agosto dividido", "2024-08-01", "2024-08-01", "2024-09-01", "1", "26440612/31000000", "10000", "85.29", "10085.29"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			s := Saldo{Valor: rat("10000"), InicioCorrecao: data(c.corr), InicioJuros: data(c.juros)}
			a := atualizar(t, l, Criterios{Regime: RegimeLegal}, s, data(c.ate))
			conferir(t, "Fator", a.Fator, c.fator)
			conferir(t, "JurosPercentual", a.JurosPercentual, c.pct)
			conferir(t, "Corrigido", a.Corrigido, c.corrigido)
			conferir(t, "Juros", a.Juros, c.jr)
			conferir(t, "Total", a.Total, c.total)
		})
	}
}

func TestIndiceFaltando(t *testing.T) {
	l := leitorFalso{
		motor.SerieIPCA:      {"2024-10": "0.50", "2024-12": "0.50"},
		motor.SerieTaxaLegal: {"2024-10": "0.40", "2024-11": "0.45"},
	}
	_, err := Carregar(context.Background(), l, data("2024-10-01"), data("2025-01-01"), Criterios{})
	var ei *motor.ErroDeIndices
	if !errors.As(err, &ei) {
		t.Fatalf("erro = %v, quer ErroDeIndices", err)
	}
	want := []motor.Faltando{{Serie: motor.SerieIPCA, Meses: []string{"2024-11"}}, {Serie: motor.SerieTaxaLegal, Meses: []string{"2024-12"}}}
	if len(ei.Faltando) != 2 || ei.Faltando[0].Serie != want[0].Serie || ei.Faltando[0].Meses[0] != "2024-11" ||
		ei.Faltando[1].Serie != want[1].Serie || ei.Faltando[1].Meses[0] != "2024-12" {
		t.Errorf("faltando = %+v, quer %+v", ei.Faltando, want)
	}
}

func TestRecusas(t *testing.T) {
	casos := []struct {
		nome  string
		de    string
		c     Criterios
		campo string
	}{
		{"CC/1916", "2002-12-31", Criterios{}, "dataInicial"},
		{"regime", "2020-01-01", Criterios{Regime: "outro"}, "regime"},
		{"índice do título", "2020-01-01", Criterios{Regime: RegimeTitulo, CorrecaoTitulo: "igpm", JurosTitulo: "selic"}, "correcaoTitulo"},
		{"taxa mensal", "2020-01-01", Criterios{Regime: RegimeTitulo, CorrecaoTitulo: "inpc", JurosTitulo: "mensal"}, "jurosMensal"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := Carregar(context.Background(), leitorFalso{}, data(c.de), data("2021-01-01"), c.c)
			var ec *motor.ErroDeCampo
			if !errors.As(err, &ec) || ec.Campo != c.campo {
				t.Errorf("erro = %v, quer campo %s", err, c.campo)
			}
		})
	}
}

func TestRegimeDoTitulo(t *testing.T) {
	l := leitorFalso{motor.SerieINPC: constante("1", data("2024-01-01"), data("2025-12-01"))}
	c := Criterios{Regime: RegimeTitulo, CorrecaoTitulo: "inpc", JurosTitulo: "um_por_cento"}
	// INPC 1% em jul. a out./2024 (atravessa 30/08/2024 sem mudar) e 1% ao mês de 16/07 a 16/11: 16/31 + 3 + 15/30
	s := Saldo{Valor: rat("1000"), InicioCorrecao: data("2024-07-16"), InicioJuros: data("2024-07-16")}
	a := atualizar(t, l, c, s, data("2024-11-16"))
	conferir(t, "Fator", a.Fator, "1.04060401")
	conferir(t, "JurosPercentual", a.JurosPercentual, "249/62") // 3 + 16/31 + 15/30
	for _, k := range a.Criterios[:2] {
		if !k.PorForcaDoTitulo {
			t.Errorf("critério %s sem 'por força do título'", k.Chave)
		}
	}
}

func TestPeriodoVazio(t *testing.T) {
	s := Saldo{Valor: rat("100"), InicioCorrecao: data("2025-03-10"), InicioJuros: data("2025-03-10")}
	a := atualizar(t, leitorFalso{}, Criterios{}, s, data("2025-03-10"))
	conferir(t, "Total", a.Total, "100")
	conferir(t, "Fator", a.Fator, "1")
}

func TestSelicDoMesCorrenteFalta(t *testing.T) {
	l := leitorFalso{motor.SerieSELIC: {"2024-01": "0.97", "2024-02": "0.80", "2024-03": "0.83"}}
	c := Criterios{Regime: RegimeTitulo, CorrecaoTitulo: "nenhuma", JurosTitulo: "selic", Hoje: data("2024-03-20")}
	_, err := Carregar(context.Background(), l, data("2024-01-10"), data("2024-03-20"), c)
	var ei *motor.ErroDeIndices
	if !errors.As(err, &ei) || len(ei.Faltando) != 1 || ei.Faltando[0].Serie != motor.SerieSELIC || ei.Faltando[0].Meses[0] != "2024-03" {
		t.Fatalf("erro = %v, quer SELIC 2024-03 faltando (mês corrente parcial)", err)
	}
}

func TestIPCAETrimestralFalta(t *testing.T) {
	// a SGS 10764 sai por trimestre: em dez./2026 só vai até set./2026
	l := leitorFalso{motor.SerieIPCAE: constante("0.3", data("2026-01-01"), data("2026-09-01"))}
	c := Criterios{Regime: RegimeTitulo, CorrecaoTitulo: "ipcae", JurosTitulo: "um_por_cento"}
	_, err := Carregar(context.Background(), l, data("2026-06-01"), data("2026-12-01"), c)
	var ei *motor.ErroDeIndices
	if !errors.As(err, &ei) || len(ei.Faltando) != 1 || len(ei.Faltando[0].Meses) != 2 || ei.Faltando[0].Meses[1] != "2026-11" {
		t.Fatalf("erro = %v, quer IPCA-E 2026-10 e 2026-11 faltando", err)
	}
}

func TestIndiceAntesDosJurosSoQuandoUsado(t *testing.T) {
	l := leitorFalso{motor.SerieSELIC: constante("0.5", data("2020-01-01"), data("2020-06-01"))}
	s := Saldo{Valor: rat("1000"), InicioCorrecao: data("2020-01-01"), InicioJuros: data("2020-01-01")}
	tab, err := Carregar(context.Background(), l, data("2020-01-01"), data("2020-07-01"), Criterios{})
	if err != nil {
		t.Fatalf("Carregar sem INPC, com correção e juros juntos: %v", err)
	}
	if _, err := tab.Atualizar(s, data("2020-07-01")); err != nil {
		t.Fatalf("Atualizar: %v", err)
	}
	s.InicioJuros = data("2020-03-01")
	_, err = tab.Atualizar(s, data("2020-07-01"))
	var ei *motor.ErroDeIndices
	if !errors.As(err, &ei) || ei.Faltando[0].Serie != motor.SerieINPC || len(ei.Faltando[0].Meses) != 2 {
		t.Fatalf("erro = %v, quer INPC 2020-01 e 2020-02 faltando", err)
	}
}
