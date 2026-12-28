package civelatualizacao

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Cenário 23: o exemplo de A.7. A pesquisa escrevia 10.267,46 com o fator 1,014070; o fator certo é 1,0140651
// (1,005 × 1,004 × 1,005), e o anexo foi corrigido em 20/12/2026 para 10.267,41.
func TestExemploA7(t *testing.T) {
	r := calcular(t, seriesA7, formularioCom(map[string]any{"natureza": "contratual_liquida", "dataFinal": "2025-01-01",
		"parcelas": []map[string]any{{"valor": "10000", "dataBase": "2024-10-01"}}}))
	if got := resumo(t, r, "total"); got != "10267.41" {
		t.Errorf("total = %s, quer 10267.41", got)
	}
	l := r.Tabelas[0].Linhas[0]
	for chave, quer := range map[string]string{"fator": "1.01406510", "corrigido": "10140.65", "jurosPercentual": "1.25",
		"juros": "126.76", "saldo": "10267.41", "indices": "IPCA", "taxas": "taxa legal"} {
		if got := celula(l, chave); got != quer {
			t.Errorf("%s = %q, quer %q", chave, got, quer)
		}
	}
	if len(r.Avisos) == 0 || r.Avisos[0] != avisoFixo {
		t.Errorf("avisos = %v, quer o aviso fixo primeiro", r.Avisos)
	}
	for _, k := range []string{"natureza", "termo_correcao", "termo_juros", "correcao_pos_lei", "juros_pos_lei"} {
		if _, ok := criterio(r, k); !ok {
			t.Errorf("quadro de critérios sem %s", k)
		}
	}
}

// Termos iniciais padrão por natureza (A.1; cenário 22).
func TestTermosPorNatureza(t *testing.T) {
	casos := []struct {
		natureza, arbitramento string
		correcao, juros        string
		fonteJuros             string
	}{
		{"contratual_liquida", "", "2025-01-10", "2025-01-10", fonte397},
		{"titulo_extrajudicial", "", "2025-01-10", "2025-01-10", fonte397},
		{"contratual_iliquida", "", "2025-01-10", "2025-02-20", fonte405},
		{"extracontratual", "", "2025-01-10", "2025-01-10", fonte54},
		{"dano_moral", "2025-03-05", "2025-03-05", "2025-01-10", fonte54},
	}
	for _, c := range casos {
		t.Run(c.natureza, func(t *testing.T) {
			p := map[string]any{"valor": "1000", "dataBase": "2025-01-10", "dataArbitramento": c.arbitramento}
			r := calcular(t, leitorFalso{}, formularioCom(tituloSimples, map[string]any{"natureza": c.natureza,
				"dataCitacao": "2025-02-20", "dataFinal": "2025-06-10", "parcelas": []map[string]any{p}}))
			l := r.Tabelas[0].Linhas[0]
			if celula(l, "inicioCorrecao") != c.correcao || celula(l, "inicioJuros") != c.juros {
				t.Errorf("termos = %s / %s, quer %s / %s", celula(l, "inicioCorrecao"), celula(l, "inicioJuros"), c.correcao, c.juros)
			}
			if k, _ := criterio(r, "termo_juros"); k.Fonte != c.fonteJuros || !k.Padrao {
				t.Errorf("critério dos juros = %+v, quer fonte %s", k, c.fonteJuros)
			}
		})
	}
}

func TestTermoDigitadoPorForcaDoTitulo(t *testing.T) {
	r := calcular(t, leitorFalso{}, formularioCom(tituloSimples, map[string]any{"natureza": "extracontratual",
		"dataFinal": "2025-06-10", "parcelas": []map[string]any{{"valor": "1000", "dataBase": "2025-01-10", "inicioJuros": "2025-04-10"}}}))
	k, ok := criterio(r, "termo_juros_parcela_1")
	if !ok || !k.PorForcaDoTitulo || k.Escolha != "10/04/2025" {
		t.Errorf("critério = %+v, quer 10/04/2025 por força do título", k)
	}
	if got := resumo(t, r, "subtotal"); got != "1020.00" { // 1% de 10/04 a 10/06: 21/30 + 31/31 + 9/30 = 2%
		t.Errorf("subtotal = %s, quer 1020.00", got)
	}
}

// Pagamento parcial (CC 354): juros primeiro ou, pela exceção do próprio 354, capital primeiro.
func TestPagamentoParcial(t *testing.T) {
	casos := []struct{ imputacao, subtotal string }{
		// 01/03: juros 2% = 20; paga 20 de juros e 10 de capital; 990 com 2% até 01/05 = 1.009,80
		{"juros_primeiro", "1009.80"},
		// 30 no capital: 970 com 2% = 989,40, mais os 20 de juros não pagos, sem juros sobre juros
		{"capital", "1009.40"},
	}
	for _, c := range casos {
		t.Run(c.imputacao, func(t *testing.T) {
			r := calcular(t, leitorFalso{}, formularioCom(tituloSimples, map[string]any{"natureza": "contratual_liquida",
				"dataFinal": "2025-05-01", "imputacao": c.imputacao, "pagamentos": []map[string]any{{"data": "2025-03-01", "valor": "30"}},
				"parcelas": []map[string]any{{"valor": "1000", "dataBase": "2025-01-01"}}}))
			if got := resumo(t, r, "subtotal"); got != c.subtotal {
				t.Errorf("subtotal = %s, quer %s", got, c.subtotal)
			}
			if got := resumo(t, r, "pagamentosAbatidos"); got != "30.00" {
				t.Errorf("abatido = %s, quer 30.00", got)
			}
			if tot := r.Tabelas[0].Totais["saldo"]; tot == nil || *tot != c.subtotal {
				t.Errorf("total da coluna saldo = %v, quer %s", tot, c.subtotal)
			}
		})
	}
}

// Art. 523: intimação em 01/04/2025; 15 dias úteis (Paixão em 18/04 e Tiradentes em 21/04) vencem em 24/04/2025.
func TestMulta523(t *testing.T) {
	casos := []struct {
		dataBase, final, multa, total string
		aplica                        bool
	}{
		// 1.020 + 10% de honorários + multa e honorários do 523 sobre 1.020 (sem os sucumbenciais, A.8)
		{"2025-03-01", "2025-05-01", "102.00", "1326.00", true},
		// no dia do vencimento o prazo ainda não escoou: só 1.000 + 10%
		{"2025-04-24", "2025-04-24", "0.00", "1100.00", false},
	}
	for _, c := range casos {
		t.Run(c.final, func(t *testing.T) {
			r := calcular(t, leitorFalso{}, formularioCom(tituloSimples, map[string]any{"natureza": "contratual_liquida",
				"dataFinal": c.final, "honorariosPercentual": "10", "multa523": true, "dataIntimacao": "2025-04-01",
				"parcelas": []map[string]any{{"valor": "1000", "dataBase": c.dataBase}}}))
			if got := resumo(t, r, "multa523"); got != c.multa {
				t.Errorf("multa = %s, quer %s", got, c.multa)
			}
			if got := resumo(t, r, "total"); got != c.total {
				t.Errorf("total = %s, quer %s", got, c.total)
			}
			if k, _ := criterio(r, "prazo523"); !strings.Contains(k.Escolha, "24/04/2025") {
				t.Errorf("prazo = %q, quer vencimento em 24/04/2025", k.Escolha)
			}
			if avisou := strings.Contains(strings.Join(r.Avisos, "|"), "não incluídos"); avisou == c.aplica {
				t.Errorf("aviso de 523 não incluído = %v, quer %v", avisou, !c.aplica)
			}
		})
	}
}

func TestCustasCorrigidasSemJuros(t *testing.T) {
	titulo := map[string]any{"regime": "titulo", "correcaoTitulo": "inpc", "jurosTitulo": "um_por_cento"}
	l := leitorFalso{motor.SerieINPC: {"2025-01": "1", "2025-02": "1"}}
	r := calcular(t, l, formularioCom(titulo, map[string]any{"natureza": "contratual_liquida", "dataFinal": "2025-03-01",
		"parcelas": []map[string]any{{"valor": "1000", "dataBase": "2025-03-01"}},
		"custas":   []map[string]any{{"data": "2025-01-15", "valor": "200"}}}))
	if got := resumo(t, r, "custas"); got != "204.02" { // 200 × 1,01 × 1,01, sem juros
		t.Errorf("custas = %s, quer 204.02", got)
	}
	if got := resumo(t, r, "total"); got != "1204.02" {
		t.Errorf("total = %s, quer 1204.02", got)
	}
}

func TestIndiceFaltandoRecusa(t *testing.T) {
	l := leitorFalso{motor.SerieIPCA: {"2024-10": "0.50"}, motor.SerieTaxaLegal: seriesA7[motor.SerieTaxaLegal]}
	_, err := Novo().Calcular(context.Background(), entrada(formularioCom(map[string]any{"natureza": "contratual_liquida",
		"dataFinal": "2025-01-01", "parcelas": []map[string]any{{"valor": "10000", "dataBase": "2024-10-01"}}})), l)
	var ei *motor.ErroDeIndices
	if !errors.As(err, &ei) || ei.Faltando[0].Serie != motor.SerieIPCA || len(ei.Faltando[0].Meses) != 2 {
		t.Fatalf("erro = %v, quer IPCA 2024-11 e 2024-12 faltando", err)
	}
}

// Cenário 22: jul. e ago./2024 só SELIC (sem correção, Tema 1.368), ago. dividido em 29/31 e 2/31, set. IPCA + taxa legal.
func TestTransicaoDaLei(t *testing.T) {
	l := leitorFalso{
		motor.SerieSELIC:     {"2024-07": "0.91", "2024-08": "0.87"},
		motor.SerieIPCA:      {"2024-09": "0.44"},
		motor.SerieTaxaLegal: {"2024-08": "0.605306", "2024-09": "0.676227"},
	}
	r := calcular(t, l, formularioCom(map[string]any{"natureza": "contratual_liquida", "dataFinal": "2024-10-01",
		"parcelas": []map[string]any{{"valor": "1000", "dataBase": "2024-07-01"}}}))
	linha := r.Tabelas[0].Linhas[0]
	// 0,91 + 0,87 × 29/31 + 0,605306 × 2/31 + 0,676227 = 2,43915; juros sobre 1.004,40
	for chave, quer := range map[string]string{"fator": "1.00440000", "jurosPercentual": "2.43915", "juros": "24.50",
		"saldo": "1028.90", "indices": "IPCA", "taxas": "SELIC mensal; taxa legal"} {
		if got := celula(linha, chave); got != quer {
			t.Errorf("%s = %q, quer %q", chave, got, quer)
		}
	}
	for _, k := range []string{"juros_ate_lei", "agosto_2024", "correcao_pos_lei", "juros_pos_lei"} {
		if _, ok := criterio(r, k); !ok {
			t.Errorf("quadro de critérios sem %s", k)
		}
	}
}

// CPC 523, §2º: só o pagamento feito no prazo (até 24/04/2025) reduz a base da multa e dos honorários.
func TestPagamentoForaDoPrazoDo523(t *testing.T) {
	inpc := leitorFalso{motor.SerieINPC: {"2025-04": "1", "2025-05": "1"}}
	casos := []struct{ nome, data, valor, correcao, final, subtotal, multa string }{
		{"no último dia do prazo", "2025-04-24", "90000", "nenhuma", "2025-04-25", "10000.00", "1000.00"},
		// caso da revisão de 26/12/2026: multa e honorários saíam 1.000 + 1.000, R$ 18.000 a menos para o credor
		{"um dia depois do prazo", "2025-04-25", "90000", "nenhuma", "2025-04-25", "10000.00", "10000.00"},
		{"acima do débito", "2025-04-25", "150000", "nenhuma", "2025-04-25", "0.00", "10000.00"},
		// 10.000 × 1,0201 em aberto + 90.000 × 1,0201 pagos fora do prazo
		{"corrigido desde o pagamento", "2025-04-25", "90000", "inpc", "2025-06-01", "10201.00", "10201.00"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := calcular(t, inpc, formularioCom(map[string]any{"regime": "titulo", "correcaoTitulo": c.correcao,
				"jurosTitulo": "mensal", "jurosMensal": "0", "natureza": "contratual_liquida", "dataFinal": c.final,
				"multa523": true, "dataIntimacao": "2025-04-01", "pagamentos": []map[string]any{{"data": c.data, "valor": c.valor}},
				"parcelas": []map[string]any{{"valor": "100000", "dataBase": "2025-04-24"}}}))
			if s, m, h := resumo(t, r, "subtotal"), resumo(t, r, "multa523"), resumo(t, r, "honorarios523"); s != c.subtotal ||
				m != c.multa || h != c.multa {
				t.Errorf("subtotal %s, multa %s, honorários %s; quer %s, %s, %s", s, m, h, c.subtotal, c.multa, c.multa)
			}
		})
	}
}
