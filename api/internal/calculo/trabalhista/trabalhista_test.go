package trabalhista

import (
	"math/big"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Cenário 25: o exemplo do §10 de ponta a ponta, conferindo as verbas rescisórias.
func TestExemploDoParagrafo10(t *testing.T) {
	res := calcular(t, nil)
	if res.Tipo != tipoCalculo || res.Situacao != situacaoDoTipo || res.DataBase != "2026-11-30" {
		t.Fatalf("cabeçalho: %s %s %s", res.Tipo, res.Situacao, res.DataBase)
	}
	if !slices.Contains(res.Avisos, avisoFixo) || !slices.Contains(res.Avisos, avisoConferencia) {
		t.Errorf("avisos: %v", res.Avisos)
	}
	quer := []struct{ verba, quantidade, valor string }{
		{"Saldo de salário", "15 dias", "1500.00"}, {"Aviso prévio", "36 dias", "3600.00"},
		{"13º salário proporcional", "4/12", "1000.00"}, {"Férias vencidas 2023/2024", "30 dias", "3000.00"},
		{"Férias proporcionais", "12/12", "3000.00"}, {"1/3", "1/3", "2000.00"}, {"FGTS", "8%", "488.00"},
		{"Multa do art. 477", "1 salário", "3000.00"},
	}
	resc := tabela(t, res, "rescisorias")
	if len(resc.Linhas) != len(quer) {
		t.Fatalf("rescisórias: %d linhas, quer %d", len(resc.Linhas), len(quer))
	}
	for i, q := range quer {
		l := resc.Linhas[i].Valores
		if !strings.HasPrefix(*l["rubrica"], q.verba) || *l["quantidade"] != q.quantidade || *l["valor"] != q.valor {
			t.Errorf("linha %d: %s %s %s, quer %+v", i, *l["rubrica"], *l["quantidade"], *l["valor"], q)
		}
	}
	if *resc.Totais["valor"] != "17588.00" {
		t.Errorf("total das rescisórias %s", *resc.Totais["valor"])
	}
	conferirResumo(t, res.Resumo)
	if len(res.Indices) == 0 || slices.ContainsFunc(res.Criterios, func(c motor.Criterio) bool { return c.Fonte == "" }) {
		t.Errorf("índices %d; critério sem fonte em %v", len(res.Indices), res.Criterios)
	}
	if slices.ContainsFunc(res.Tabelas, func(tb motor.Tabela) bool { return tb.Chave == "mensal" }) {
		t.Error("sem pedido de jornada não há aba Mensal")
	}
}

// conferirResumo: líquido = bruto − INSS − IRRF e total = líquido + honorários (§9.1).
func conferirResumo(t *testing.T, itens []motor.Item) {
	t.Helper()
	v := map[string]*big.Rat{}
	for _, it := range itens {
		v[it.Chave], _ = new(big.Rat).SetString(it.Valor)
	}
	liquido := menos(menos(v["bruto"], v["inss"]), v["irrf"])
	if liquido.Cmp(v["liquido"]) != 0 || soma(liquido, v["honorarios"]).Cmp(v["total"]) != 0 || v["bruto"].Sign() <= 0 {
		t.Errorf("resumo não fecha: %v", itens)
	}
}

// Horas extras por competência: aba Mensal com HE e DSR, e o valor-hora pelo divisor 220.
func TestHorasExtras(t *testing.T) {
	res := calcular(t, map[string]any{"pedidoHorasExtras": true, "horasExtras": []map[string]any{
		{"competencia": "2024-01", "he50": "10"}, {"competencia": "2024-02", "he50": 5, "he100": "2"}}})
	mensal := linhas(tabela(t, res, "mensal"), "competencia")
	jan := mensal["2024-01"]
	if jan == nil || *jan["horas_extras_50"] != "204.55" || jan["dsr_horas_extras"] == nil {
		t.Fatalf("jan./2024: %v", jan)
	}
	if fev := mensal["2024-02"]; fev == nil || fev["horas_extras_100"] == nil || *fev["prescrita"] != "não" {
		t.Errorf("fev./2024: %v", fev)
	}
	liq := tabela(t, res, "liquidacao")
	if !slices.ContainsFunc(liq.Linhas, func(l motor.Linha) bool { return *l.Valores["verba"] == "Horas extras 50%" }) {
		t.Error("liquidação sem as horas extras")
	}
	if !slices.ContainsFunc(res.Criterios, func(c motor.Criterio) bool { return c.Chave == "jornada.divisor" }) {
		t.Error("critérios sem os da jornada")
	}
}

// Cenário 27: parcelas vencidas antes de 5 anos do ajuizamento saem à parte; ajuizamento tardio só alerta.
func TestPrescricao(t *testing.T) {
	res := calcular(t, map[string]any{"dataAdmissao": "2015-01-05", "ferias": nil, "pedidoHorasExtras": true,
		"horasExtras": []map[string]any{{"competencia": "2020-04", "he50": "10"}, {"competencia": "2020-06", "he50": "10"}}})
	presc := linhas(tabela(t, res, "prescritas"), "competencia")
	if presc["2020-04"] == nil || presc["2020-06"] != nil || *presc["2020-04"]["motivo"] != "quinquenal" {
		t.Errorf("prescritas: %v", presc)
	}
	if mensal := linhas(tabela(t, res, "mensal"), "competencia"); *mensal["2020-04"]["prescrita"] != "sim" {
		t.Errorf("mensal 2020-04 não marcada como prescrita")
	}
	for _, it := range res.Resumo {
		if it.Chave == "prescrito" && it.Valor == "0.00" {
			t.Error("resumo sem o valor prescrito")
		}
	}
	tardio := calcular(t, map[string]any{"dataDispensa": "2023-03-15", "ferias": nil, "dataAjuizamento": "2025-06-10"})
	if !slices.ContainsFunc(tardio.Avisos, func(a string) bool { return strings.Contains(a, "bienal") }) {
		t.Errorf("sem alerta de prescrição bienal: %v", tardio.Avisos)
	}
}

// Danos morais: a parcela da rescisão entra na liquidação com a regra própria (juros desde o ajuizamento).
func TestDanoMoral(t *testing.T) {
	res := calcular(t, map[string]any{"pedidoDanoMoral": true, "valorDanoMoral": "10000", "dataArbitramento": "2026-01-10"})
	l := linhas(tabela(t, res, "liquidacao"), "vencimento")["2026-01-10"]
	if l == nil || *l["nominal"] != "10000.00" || *l["juros"] == "0.00" {
		t.Errorf("dano moral na liquidação: %v", l)
	}
}

// CLT art. 149: a prescrição das férias conta do fim do concessivo (ou do contrato), não da rescisão. Admissão em
// 02/05/2012 e nenhuma gozada: cada período em dobro com 1/3 vale 8.000; o concessivo do 7º acaba em 01/05/2020.
func TestPrescricaoDasFerias(t *testing.T) {
	casos := []struct {
		nome, ajuizamento string
		quinquenal        bool
		prescrito, m467   string
	}{
		// caso da revisão de 26/12/2026: nada prescrevia, R$ 56.000 a mais no pedido
		{"sete períodos fora dos 5 anos", "2025-06-10", true, "56000.00", "24841.67"},
		{"último dia do 7º período", "2025-05-01", true, "48000.00", "28841.67"},
		{"dia seguinte", "2025-05-02", true, "56000.00", "24841.67"},
		{"sem a quinquenal", "2025-06-10", false, "0.00", "52841.67"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			res := calcular(t, map[string]any{"dataAdmissao": "2012-05-02", "ferias": nil, "dataAjuizamento": c.ajuizamento,
				"prescricaoQuinquenal": c.quinquenal, "pedidoMulta467": true})
			for _, it := range res.Resumo {
				if it.Chave == "prescrito" && it.Valor != c.prescrito {
					t.Errorf("prescrito = %s, quer %s", it.Valor, c.prescrito)
				}
			}
			for _, l := range tabela(t, res, "rescisorias").Linhas {
				if v := l.Valores; strings.HasPrefix(*v["rubrica"], "Multa do art. 467") && *v["valor"] != c.m467 {
					t.Errorf("multa do 467 = %s, quer %s", *v["valor"], c.m467)
				}
			}
		})
	}
}
