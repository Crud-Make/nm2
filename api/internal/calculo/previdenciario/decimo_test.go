package previdenciario

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// 13º: renda de dezembro × meses/12; o mês com 15 dias ou mais conta (Lei 4.090/62, art. 1º, §2º).
func TestDecimoTerceiro(t *testing.T) {
	casos := []struct {
		nome  string
		mudar map[string]any
		ano   int
		meses int
		valor string // "" = sem 13º no ano
	}{
		{"DIB dia 10: outubro conta (22 dias)", map[string]any{"dib": "2025-10-10", "rmi": "1621.00"}, 2025, 3, "405.25"},
		{"DIB dia 20: outubro não conta (12 dias)", map[string]any{"dib": "2025-10-20", "rmi": "1621.00"}, 2025, 2,
			"270.17"},
		{"ano final com cessação: proporcional", map[string]any{"dib": "2025-10-10", "rmi": "1621.00",
			"dataFinal": "2026-05-20", "cessou": true}, 2026, 5, "677.24"}, // 1.621 × 1,0027 = 1.625,38 (DIB em out.) × 5/12
		{"ano final sem cessação: sem 13º", map[string]any{"dib": "2025-10-10", "rmi": "1621.00",
			"dataFinal": "2026-05-20"}, 2026, 0, ""},
		{"D13 só dezembro", map[string]any{"dib": "2025-10-10", "rmi": "1621.00", "dataFinal": "2026-05-20",
			"cessou": true, "decimoAnoFinal": "dezembro"}, 2026, 0, ""},
		{"ano final cessado com dia 10: maio não conta", map[string]any{"dib": "2025-10-10", "rmi": "1621.00",
			"dataFinal": "2026-05-10", "cessou": true}, 2026, 4, "541.79"},
		{"BPC sem 13º", map[string]any{"natureza": "assistencial", "rmi": nil}, 2025, 0, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p := novoPedido(t, c.mudar)
			rendas, _ := rendasDe(t, novoLeitor(t), p)
			var achou *decimo
			for _, d := range calcularDecimos(p, rendas) {
				if d.ano == c.ano {
					achou = &d
				}
			}
			switch {
			case c.valor == "" && achou != nil:
				t.Fatalf("não esperava 13º em %d: %+v", c.ano, achou)
			case c.valor == "":
			case achou == nil:
				t.Fatalf("sem 13º em %d", c.ano)
			case achou.meses != c.meses || texto(achou.devido, 2, false) != c.valor:
				t.Fatalf("13º de %d: %d/12 = %s; esperava %d/12 = %s", c.ano, achou.meses,
					texto(achou.devido, 2, false), c.meses, c.valor)
			}
		})
	}
}

// O 13º entra como linha própria "AAAA-13" depois de dezembro.
func TestLinhaDoDecimo(t *testing.T) {
	p := novoPedido(t, map[string]any{"dib": "2025-10-10", "rmi": "1621.00", "dataFinal": "2026-01-31"})
	rendas, _ := rendasDe(t, novoLeitor(t), p)
	linhas := montarLinhas(p, rendas, calcularDecimos(p, rendas))
	var comps []string
	for _, l := range linhas {
		comps = append(comps, l.competencia)
	}
	if len(comps) != 5 || comps[3] != "2025-13" || comps[4] != "2026-01" {
		t.Fatalf("ordem das competências: %v", comps)
	}
}

// O 13º que o INSS já pagou sai da linha "AAAA-13", e só dela. DIB 10/10/2025, RMI de R$ 1.621,00, até 31/01/2026:
// 13º de 2025 = 1.621,00 × 3/12 = 405,25. Recebidos 300,00, sobram 105,25; recebidos 500,00, sobra zero, e os 94,75 a
// mais não descem para outra competência (Tema 1.207 STJ). Sem informar nada, entra inteiro e o resultado avisa.
func TestDecimoRecebidoSaiDaCompetenciaDele(t *testing.T) {
	casos := []struct {
		nome, recebido, diferenca string
		avisa                     bool
	}{
		{"parte paga", "300.00", "105.25", false},
		{"pago a mais: nunca negativo", "500.00", "0.00", false},
		{"nada pago, dito com zero", "0", "405.25", false},
		{"não informado", "", "405.25", true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			mudar := map[string]any{"dib": "2025-10-10", "rmi": "1621.00", "dataFinal": "2026-01-31",
				"dataAjuizamento": "2026-02-01"}
			if c.recebido != "" {
				mudar["decimosRecebidos"] = []map[string]any{{"ano": 2025, "valor": c.recebido}}
			}
			res := calcularComTudo(t, mudar)
			if got := celula(t, res, "2025-13", "diferenca"); got != c.diferenca {
				t.Errorf("diferença do 13º = %s, quero %s", got, c.diferenca)
			}
			if got := celula(t, res, "2026-01", "recebido"); got != "0.00" {
				t.Errorf("o 13º recebido desceu para janeiro: %s", got)
			}
			if got := strings.Contains(strings.Join(res.Avisos, "\n"), "13º não abatido em 2025:"); got != c.avisa {
				t.Errorf("aviso do 13º = %v, quero %v: %q", got, c.avisa, res.Avisos)
			}
		})
	}
}

// Os anos sem recebido informado saem juntos no aviso; o já informado e o prescrito ficam de fora.
func TestAvisoDizOsAnosSemDesconto(t *testing.T) {
	p := novoPedido(t, map[string]any{"dib": "2019-01-01", "rmi": "3000.00", "dataFinal": "2023-12-31",
		"dataAjuizamento": "2025-06-10", "decimosRecebidos": []map[string]any{{"ano": 2021, "valor": "3000.00"}}})
	rendas, _ := rendasDe(t, novoLeitor(t), p)
	// Ajuizada em 10/06/2025, o corte é 10/06/2020: o 13º de 2019 (devido em 01/01/2020) prescreveu.
	avisos := avisoSemDesconto(p, calcularDecimos(p, rendas))
	if len(avisos) != 1 || !strings.Contains(avisos[0], "13º não abatido em 2020, 2022, 2023:") {
		t.Errorf("avisos %q", avisos)
	}
}

// calcularComTudo roda a conta inteira com todas as séries que a atualização pede.
func calcularComTudo(t *testing.T, mudar map[string]any) motor.Resultado {
	t.Helper()
	l := novoLeitor(t)
	for nome, serie := range novoLeitorAtualizacao(t).series {
		if l[nome] == nil {
			l[nome] = serie
		}
	}
	res, err := Novo().Calcular(t.Context(), motor.Entrada{Formulario: formularioBase(mudar), Hoje: hojeDeTeste}, l)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// celula lê uma coluna da tabela de parcelas.
func celula(t *testing.T, res motor.Resultado, competencia, coluna string) string {
	t.Helper()
	for _, l := range res.Tabelas[0].Linhas {
		if *l.Valores["competencia"] == competencia {
			return *l.Valores[coluna]
		}
	}
	t.Fatalf("sem a linha %s", competencia)
	return ""
}
