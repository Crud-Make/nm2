package trabalhista

import (
	"context"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/liquidacao"
)

// Cenários 4 e 42: campo errado ou data impossível volta 422 com a chave do formulário, sem calcular nada.
func TestValidacao(t *testing.T) {
	he := func(linha map[string]any) map[string]any {
		return map[string]any{"pedidoHorasExtras": true, "horasExtras": []map[string]any{linha}}
	}
	casos := []struct {
		nome  string
		mudar map[string]any
		campo string
	}{
		{"sem admissão", map[string]any{"dataAdmissao": nil}, "dataAdmissao"},
		{"data impossível", map[string]any{"dataDispensa": "2025-02-30"}, "dataDispensa"},
		{"admissão depois da dispensa", map[string]any{"dataAdmissao": "2025-04-01"}, "dataDispensa"},
		{"ajuizamento antes da admissão", map[string]any{"dataAjuizamento": "2022-01-01"}, "dataAjuizamento"},
		{"citação antes do ajuizamento", map[string]any{"dataCitacao": "2025-06-01"}, "dataCitacao"},
		{"cálculo antes do ajuizamento", map[string]any{"dataCalculo": "2025-05-01"}, "dataCalculo"},
		{"cálculo no futuro", map[string]any{"dataCalculo": "2027-01-01"}, "dataCalculo"},
		{"mais de 600 competências", map[string]any{"dataAdmissao": "1975-01-01", "ferias": nil}, "dataAdmissao"},
		{"modalidade inválida", map[string]any{"modalidadeRescisao": "demissao"}, "modalidadeRescisao"},
		{"tipo errado", map[string]any{"vara": 3}, "vara"},
		{"salário zero", map[string]any{"salarioBase": "0"}, "salarioBase"},
		{"histórico fora do contrato", map[string]any{"historicoSalarial": []map[string]any{{"competencia": "2021-01",
			"valor": "2000"}}}, "historicoSalarial[0].competencia"},
		{"férias fora do contrato", map[string]any{"ferias": []map[string]any{{"inicio": "2021-01-01"}}}, "ferias[0].inicio"},
		{"TRCT sem rubrica", map[string]any{"trct": []map[string]any{{"valor": "10"}}}, "trct[0].rubrica"},
		{"TRCT rubrica inválida", map[string]any{"trct": []map[string]any{{"rubrica": "x", "valor": "1"}}}, "trct[0].rubrica"},
		{"pagamento antes da dispensa", map[string]any{"dataPagamentoRescisorias": "2025-03-01"}, "dataPagamentoRescisorias"},
		{"antecipada sem termo", map[string]any{"modalidadeRescisao": "rescisao_antecipada_prazo_empregador"}, "fimDoPrazo"},
		{"dano moral sem valor", map[string]any{"pedidoDanoMoral": true, "dataArbitramento": "2026-01-10"}, "valorDanoMoral"},
		{"diferenças sem extrato", map[string]any{"pedidoDiferencasFGTS": true}, "fgtsDepositado"},
		{"HE sem linhas", map[string]any{"pedidoHorasExtras": true}, "horasExtras"},
		{"HE competência ruim", he(map[string]any{"competencia": "2024-13", "he50": "1"}), "horasExtras[0].competencia"},
		{"HE negativa", he(map[string]any{"competencia": "2024-01", "he50": "-1"}), "horasExtras[0].he50"},
		{"jornada-tipo sem saída", map[string]any{"pedidoHorasExtras": true, "formaHorasExtras": porJornadaTipo,
			"jornadaEntrada": "08:00", "jornadaDiasPorSemana": 5}, "jornadaSaida"},
		{"insalubridade sem grau", map[string]any{"pedidoInsalubridade": true}, "grauInsalubridade"},
		{"periculosidade fim antes do início", map[string]any{"pedidoPericulosidade": true,
			"inicioPericulosidade": "2024-01-01", "fimPericulosidade": "2023-01-01"}, "fimPericulosidade"},
		{"título sem índice", map[string]any{"regime": liquidacao.RegimeTitulo, "jurosTitulo": "selic"}, "correcaoTitulo"},
		{"honorários acima de 15%", map[string]any{"honorariosPercentual": "20"}, "honorariosPercentual"},
		{"decisão inválida", map[string]any{"prePosLei": "SELIC"}, "prePosLei"},
		{"lista acima do limite", map[string]any{"trct": make([]map[string]any, 31)}, "trct"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := Novo().Calcular(context.Background(),
				motor.Entrada{Formulario: formularioDoExemplo(c.mudar), Hoje: hojeDeTeste}, leitorFalso{})
			if got := campoDoErro(err); got != c.campo {
				t.Errorf("campo = %q (%v), quer %q", got, err, c.campo)
			}
		})
	}
}

// Os padrões do formulário chegam às peças: booleanos verdadeiros e as primeiras opções do §8.
func TestPadroes(t *testing.T) {
	f, err := lerFormulario(formularioDoExemplo(nil))
	if err != nil {
		t.Fatal(err)
	}
	p, err := validar(f, hojeDeTeste)
	if err != nil {
		t.Fatal(err)
	}
	o, r := p.opcoes, p.rescisao
	if !o.PrescricaoQuinquenal || !o.DeduzirINSS || o.PrePosLei != liquidacao.PreIPCATR || o.Regime != liquidacao.RegimeTST713 {
		t.Errorf("opções: %+v", o)
	}
	if !r.Multa467Inclui40 || r.BaseMulta477 != "salario" || p.contrato.DiasDeAviso != 36 || p.temJornada {
		t.Errorf("rescisão: %+v, aviso %d", r, p.contrato.DiasDeAviso)
	}
	if !p.contrato.DataCalculo.Equal(dia("2026-11-30")) || p.contrato.Salarios["2025-03"].RatString() != "3000" {
		t.Errorf("contrato: %+v", p.contrato)
	}
}

// Mês do salário mínimo faltando na insalubridade recusa a conta com a série e o mês (regra geral 4).
func TestSalarioMinimoFaltando(t *testing.T) {
	_, err := Novo().Calcular(context.Background(), motor.Entrada{Formulario: formularioDoExemplo(map[string]any{
		"pedidoInsalubridade": true, "grauInsalubridade": "20"}), Hoje: hojeDeTeste},
		leitorFalso{faltando: motor.SerieSalarioMinimo + " 2024-06"})
	if _, ok := errorsAsIndices(err); !ok {
		t.Fatalf("quer ErroDeIndices, veio %v", err)
	}
}
