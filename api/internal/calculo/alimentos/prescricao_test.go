package alimentos

import "testing"

func TestLimiteDaPrescricao(t *testing.T) {
	casos := []struct {
		nome   string
		mudar  map[string]any
		venc   string
		limite string
	}{
		{"sem nascimento: 2 anos do vencimento", nil, "2024-03-10", "2026-03-10"},
		{"pai com poder familiar: corre dos 18 anos", map[string]any{"dataNascimentoAlimentando": "2008-05-20"},
			"2024-03-10", "2028-05-20"},
		{"já maior no vencimento: 2 anos do vencimento", map[string]any{"dataNascimentoAlimentando": "2000-05-20"},
			"2024-03-10", "2026-03-10"},
		{"emancipado antes dos 18: corre da emancipação",
			map[string]any{"dataNascimentoAlimentando": "2008-05-20", "dataEmancipacao": "2025-01-15"},
			"2024-03-10", "2027-01-15"},
		{"emancipação depois dos 18 não adia",
			map[string]any{"dataNascimentoAlimentando": "2005-05-20", "dataEmancipacao": "2024-01-15"},
			"2023-06-10", "2025-06-10"},
		{"avô: só a suspensão até os 16 anos",
			map[string]any{"dataNascimentoAlimentando": "2008-05-20", "vinculoAlimentante": vinculoOutro},
			"2024-06-10", "2026-06-10"},
		{"avô, menor de 16 no vencimento", map[string]any{"dataNascimentoAlimentando": "2010-05-20",
			"vinculoAlimentante": vinculoOutro}, "2024-03-10", "2028-05-20"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p := novoPedido(t, c.mudar)
			if got := limitePrescricao(fimDaSuspensao(p), dia(c.venc)); formatar(got) != c.limite {
				t.Errorf("limite = %s, quer %s", formatar(got), c.limite)
			}
		})
	}
}

// Prescrita = em aberto com limite antes do ajuizamento; sai do total e vai para a tabela à parte (cenário 19).
func TestPrescritasAntesDoAjuizamento(t *testing.T) {
	casos := []struct {
		nome       string
		mudar      map[string]any
		prescritas int
	}{
		{"sem nascimento: vencidas até 10/11/2024", nil, 11},
		{"filho menor: nada prescreve", map[string]any{"dataNascimentoAlimentando": "2012-01-01"}, 0},
		{"prescrição desligada", map[string]any{"aplicarPrescricao": false}, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p := novoPedido(t, c.mudar)
			ps := prestacoesDe(t, novoLeitor(t), p)
			marcarLimites(p, ps)
			marcarPrescritas(p, ps)
			n := 0
			for _, x := range ps {
				if x.prescrita {
					n++
				}
			}
			if n != c.prescritas {
				t.Errorf("prescritas = %d, quer %d", n, c.prescritas)
			}
		})
	}
}
