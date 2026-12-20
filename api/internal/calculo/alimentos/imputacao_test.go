package alimentos

import "testing"

// fixo100 são 4 prestações de R$ 100 (jan. a abr./2025, dia 10) com os pagamentos dados.
func fixo100(t *testing.T, pagamentos ...map[string]any) (pedido, []*prestacao) {
	t.Helper()
	p := novoPedido(t, map[string]any{"modalidade": valorFixo, "valor": "100", "percentual": nil,
		"inicio": "2025-01-01", "fim": "2025-04-30", "dataAjuizamento": nil, "pagamentos": pagamentos})
	ps, err := cronograma(p, vencimentos(p), nil)
	if err != nil {
		t.Fatal(err)
	}
	marcarLimites(p, ps)
	return p, ps
}

func imputarTeste(t *testing.T, p pedido, ps []*prestacao) string {
	t.Helper()
	sobra, err := imputar(p, ps, atualizadorFalso(t))
	if err != nil {
		t.Fatal(err)
	}
	return sobra.FloatString(2)
}

// Sem indicação: na vencida mais antiga, juros antes do capital (CC 354 e 355). O atualizador falso conta 0,1% ao dia.
func TestImputacaoMaisAntigaJurosPrimeiro(t *testing.T) {
	p, ps := fixo100(t, map[string]any{"data": "2025-03-10", "valor": "50"})
	imputarTeste(t, p, ps)
	// janeiro: 59 dias → juros 5,90; os 44,10 restantes vão no capital, que passa a correr de 10/03
	conferir(t, "capital de janeiro", ps[0].capital.Valor, "55.9")
	conferir(t, "juros pendentes de janeiro", ps[0].jurosPendentes, "0")
	conferir(t, "pago em janeiro", ps[0].pago, "50")
	if formatar(ps[0].capital.InicioJuros) != "2025-03-10" {
		t.Errorf("juros do saldo correm de %s, quer 2025-03-10", formatar(ps[0].capital.InicioJuros))
	}
	conferir(t, "capital de fevereiro", ps[1].capital.Valor, "100")
}

func TestImputacaoSoNosJuros(t *testing.T) {
	p, ps := fixo100(t, map[string]any{"data": "2025-03-10", "valor": "4"})
	imputarTeste(t, p, ps)
	conferir(t, "capital de janeiro", ps[0].capital.Valor, "100")
	conferir(t, "juros pendentes de janeiro", ps[0].jurosPendentes, "1.9")
	if situacao(ps[0]) != "parcial" {
		t.Errorf("situação = %s, quer parcial", situacao(ps[0]))
	}
}

// CC 354, parte final: com quitação por conta do capital, o capital vai antes dos juros.
func TestImputacaoCapitalPrimeiro(t *testing.T) {
	p, ps := fixo100(t, map[string]any{"data": "2025-03-10", "valor": "50", "imputacao": capitalPrimeiro})
	imputarTeste(t, p, ps)
	conferir(t, "capital de janeiro", ps[0].capital.Valor, "50")
	conferir(t, "juros pendentes de janeiro", ps[0].jurosPendentes, "5.9")
}

// A sobra passa para a seguinte; a de março, que vence no dia do pagamento, entra sem juros.
func TestImputacaoSobraPassaParaASeguinte(t *testing.T) {
	p, ps := fixo100(t, map[string]any{"data": "2025-03-10", "valor": "250"})
	imputarTeste(t, p, ps)
	// janeiro 105,90 + fevereiro (28 dias) 102,80 = 208,70; sobram 41,30 para março
	for i, want := range []string{"0", "0", "58.7", "100"} {
		conferir(t, "capital "+ps[i].competencia.String(), ps[i].capital.Valor, want)
	}
	if situacao(ps[0]) != "paga" || situacao(ps[2]) != "parcial" || situacao(ps[3]) != "em aberto" {
		t.Errorf("situações: %s %s %s", situacao(ps[0]), situacao(ps[2]), situacao(ps[3]))
	}
}

// Indicada (CC 352): vai na prestação do mês indicado, mesmo havendo mais antiga em aberto.
func TestImputacaoIndicada(t *testing.T) {
	p, ps := fixo100(t, map[string]any{"data": "2025-03-10", "valor": "102.80", "prestacaoIndicada": "2025-02"})
	imputarTeste(t, p, ps)
	conferir(t, "capital de janeiro", ps[0].capital.Valor, "100")
	conferir(t, "capital de fevereiro", ps[1].capital.Valor, "0")
}

// Antes do vencimento: abate a do mês sem encargos (o atualizador falso falha se for chamado antes do início).
func TestImputacaoAntesDoVencimento(t *testing.T) {
	p, ps := fixo100(t, map[string]any{"data": "2025-01-05", "valor": "130"})
	imputarTeste(t, p, ps)
	conferir(t, "capital de janeiro", ps[0].capital.Valor, "0")
	conferir(t, "capital de fevereiro", ps[1].capital.Valor, "70")
	conferir(t, "nominal de fevereiro", ps[1].nominal, "70")
}

func TestImputacaoPagoAMais(t *testing.T) {
	p, ps := fixo100(t, map[string]any{"data": "2025-01-05", "valor": "450"})
	if sobra := imputarTeste(t, p, ps); sobra != "50.00" {
		t.Errorf("sobra = %s, quer 50.00", sobra)
	}
}
