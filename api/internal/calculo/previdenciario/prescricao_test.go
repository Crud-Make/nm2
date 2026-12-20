package previdenciario

import (
	"testing"
)

// Súmula 85: prescrita se o 1º dia de M+1 é anterior a ajuizamento − 5 anos; a DER suspende até a decisão.
func TestPrescricao(t *testing.T) {
	base := map[string]any{"dib": "2019-12-01", "rmi": "1500.00", "dataFinal": "2026-06-30",
		"dataAjuizamento": "2026-01-15"}
	com := func(extra map[string]any) map[string]any {
		m := map[string]any{}
		for k, v := range base {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	casos := []struct {
		nome     string
		mudar    map[string]any
		ultima   string // última competência prescrita ("" = nenhuma)
		primeira string // primeira não prescrita
		decimo20 bool   // 13º de 2020 prescrito
	}{
		{"sem suspensão", base, "2020-12", "2021-01", true},
		// 183 dias de processo administrativo: o limite recua de 15/01/2021 para 16/07/2020.
		{"com suspensão", com(map[string]any{"der": "2020-06-01", "decisaoAdministrativa": "2020-12-01"}),
			"2020-06", "2020-07", false},
		{"incapaz", com(map[string]any{"incapaz": true}), "", "2019-12", false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			p := novoPedido(t, c.mudar)
			if c.ultima != "" {
				if m, _ := lerMes(c.ultima); !prescrita(p, m) {
					t.Errorf("%s deveria estar prescrita (limite %s)", c.ultima, limitePrescricao(p).Format("2006-01-02"))
				}
			}
			if m, _ := lerMes(c.primeira); prescrita(p, m) {
				t.Errorf("%s não deveria estar prescrita (limite %s)", c.primeira, limitePrescricao(p).Format("2006-01-02"))
			}
			if prescrita(p, mes(2020*12+11)) != c.decimo20 {
				t.Errorf("13º de 2020: prescrito = %v", !c.decimo20)
			}
		})
	}
}

// Tema 1.207: a diferença é max(devido − recebido, 0) mês a mês, nunca negativa.
func TestDescontoMesAMesNuncaNegativo(t *testing.T) {
	p := novoPedido(t, map[string]any{"dib": "2025-03-01", "rmi": "2000.00", "dataFinal": "2025-05-31",
		"recebidos": []map[string]any{{"competencia": "2025-03", "valor": "2500.00"},
			{"competencia": "2025-04", "valor": "800.00"}}})
	rendas, _ := rendasDe(t, novoLeitor(t), p)
	esperado := map[string]string{"2025-03": "0.00", "2025-04": "1200.00", "2025-05": "2000.00"}
	for _, l := range montarLinhas(p, rendas, nil) {
		if got := texto(l.diferenca, 2, false); got != esperado[l.competencia] {
			t.Errorf("%s: diferença %s, esperava %s", l.competencia, got, esperado[l.competencia])
		}
	}
}
