package execucao

import "testing"

// TestLeiMaisBenefica é o cenário 31 e 32: cada versão vigente entre o fato e hoje, aplicada inteira a mais benéfica.
func TestLeiMaisBenefica(t *testing.T) {
	casos := []struct {
		nome   string
		fato   string
		p      perfil
		versao string
		texto  string
		vedaLC bool
	}{
		{"comum primário depois da 15.402: 1/6", "2026-06-01", perfil{reincidencia: primario}, "V4", "1/6", false},
		{"comum primário antes da 15.402 mantém 16%", "2026-04-01", perfil{reincidencia: primario}, "V3", "16%", false},
		{"comum primário de 2021: 16%", "2021-05-01", perfil{reincidencia: primario}, "V2", "16%", false},
		{"comum de 2015: 1/6", "2015-05-01", perfil{reincidencia: reincidenteGenerico}, "V1", "1/6", false},
		{"violento primário depois da 15.402: 25%", "2026-06-10", perfil{violencia: true, reincidencia: primario},
			"V4", "25%", false},
		{"violento reincidente genérico na V4: 30% (II)", "2026-06-10",
			perfil{violencia: true, reincidencia: reincidenteGenerico}, "V4", "30%", false},
		{"Título XII primário com violência na V4: 1/6", "2026-06-10",
			perfil{tituloXII: true, violencia: true, reincidencia: primario}, "V4", "1/6", false},
		{"Título XII de 2023 com violência: 1/6 retroage", "2023-01-08",
			perfil{tituloXII: true, violencia: true, reincidencia: primario}, "V4", "1/6", false},
		{"hediondo de 2005: 1/6 (Súmula 471)", "2005-01-01", perfil{hediondo: true, reincidencia: primario},
			"V0", "1/6", false},
		{"hediondo primário de 2019: 2/5 (empate com V2 fica a do fato)", "2019-01-01",
			perfil{hediondo: true, reincidencia: primario}, "V1", "2/5", false},
		{"hediondo reincidente específico de 2019: 3/5", "2019-01-01",
			perfil{hediondo: true, reincidencia: reincidenteEspecifico}, "V1", "3/5", false},
		{"hediondo com morte de 2021: 50% e veda LC", "2021-01-01",
			perfil{hediondo: true, morte: true, reincidencia: primario}, "V2", "50%", true},
		{"hediondo com morte, reincidente genérico de 2021: VI a", "2021-01-01",
			perfil{hediondo: true, morte: true, reincidencia: reincidenteGenerico}, "V2", "50%", true},
		{"hediondo sem morte, reincidente genérico de 2021: 40% (Tema 1.084)", "2021-01-01",
			perfil{hediondo: true, reincidencia: reincidenteGenerico}, "V2", "40%", false},
		{"feminicídio de 2025: 55% e veda LC", "2025-01-15", perfil{feminicidio: true, reincidencia: primario},
			"V2b", "55%", true},
		{"hediondo de 2026-04: 70%", "2026-04-10", perfil{hediondo: true, reincidencia: primario}, "V3", "70%", false},
		{"comando de organização de 2026-06: 75% e veda LC", "2026-06-10", perfil{comando: true, reincidencia: primario},
			"V4", "75%", true},
		{"mãe, sem violência, fato de 2010: 1/8 retroage", "2010-01-01",
			perfil{especial: true, reincidencia: primario}, "V2", "1/8", false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			fato, _ := data("f", c.fato, true)
			e := maisBenefica(condenacao{fato: fato, perfil: c.p}, hojeTeste)
			if e.versao.chave != c.versao || e.regra.texto != c.texto || e.regra.vedaLC != c.vedaLC {
				t.Errorf("veio %s %s veda=%v (%v), quer %s %s veda=%v", e.versao.chave, e.regra.texto, e.regra.vedaLC,
					e.testadas, c.versao, c.texto, c.vedaLC)
			}
		})
	}
}
