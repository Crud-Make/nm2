package previdenciario

import "testing"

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
