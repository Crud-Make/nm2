package prescricaopenal

import "testing"

// Cenário 34: furto simples, 20 anos no fato, pena de 1a2m → 4 anos pela metade = 2 anos;
// 10/03/2022 + 2 anos − 1 dia = 09/03/2024, antes da sentença de 05/05/2025.
func TestFurtoDoParagrafo8(t *testing.T) {
	r := calcular(t, form(furto))
	if got := resumo(t, r, "retroativa"); got != "Consumada em 2024-03-09" {
		t.Errorf("retroativa = %q", got)
	}
	if got := resumo(t, r, "status"); got != "Consumada em 2024-03-09 ("+nomeRetroativa+")" || !r.Resumo[0].Destaque {
		t.Errorf("status = %q", got)
	}
	if l := r.Tabelas[0].Linhas[1]; *l.Valores["situacao"] != "Consumada em 2024-03-09" || l.Marca != "prescrita" {
		t.Errorf("Prazos, retroativa: %s", *l.Valores["situacao"])
	}
	ivs := intervalosDe(r, nomeRetroativa)
	if len(ivs) != 1 || *ivs[0].Valores["deData"] != "2022-03-10" || *ivs[0].Valores["dias"] != "1152" ||
		ivs[0].Marca != "prescrita" {
		t.Errorf("intervalo da retroativa: %+v", ivs)
	}
	if prazoDe(t, r, nomeRetroativa) != "2 anos" || prazoDe(t, r, nomeAbstrata) != "4 anos" {
		t.Errorf("prazos %s / %s", prazoDe(t, r, nomeRetroativa), prazoDe(t, r, nomeAbstrata))
	}
}

// As outras espécies do mesmo exemplo: a abstrata para no trânsito para a acusação, a intercorrente segue aberta.
func TestFurtoDemaisEspecies(t *testing.T) {
	r := calcular(t, form(furto))
	if got := resumo(t, r, "abstrata"); got != "Não consumada; contagem encerrada em 2025-05-20 (Trânsito para a acusação)" {
		t.Errorf("abstrata = %q", got)
	}
	if got := resumo(t, r, "intercorrente"); got != "Não consumada; próxima data 2027-05-04" {
		t.Errorf("intercorrente = %q", got)
	}
	// Tema 788: trânsito para a acusação depois de 12/11/2020, a executória espera o trânsito para ambas
	if got := resumo(t, r, "executoria"); got != "Não calculada: sem trânsito para ambas as partes" {
		t.Errorf("executória = %q", got)
	}
	if l := r.Tabelas[0].Linhas[3]; l.Valores["prazo"] != nil || len(r.Tabelas[0].Linhas) != 4 {
		t.Errorf("Prazos da executória não calculada: %v", l.Valores)
	}
	if r.Avisos[0] != avisoFixo || r.Avisos[1] != avisoCriminal || len(r.Indices) != 0 {
		t.Errorf("avisos %v", r.Avisos)
	}
}

func TestFimDoPrazoCP10(t *testing.T) {
	casos := []struct {
		inicio string
		meses  int
		fim    string
	}{
		{"2022-03-10", 24, "2024-03-09"},
		{"2022-03-01", 24, "2024-02-29"},
		{"2024-02-29", 12, "2025-02-28"},
		{"2021-01-31", 1, "2021-02-28"},
		{"2020-01-01", 12, "2020-12-31"},
	}
	for _, c := range casos {
		if got := dataBR(fimDoPrazo(dia(c.inicio), c.meses)); got != dataBR(dia(c.fim)) {
			t.Errorf("%s + %d meses = %s, quer %s", c.inicio, c.meses, got, c.fim)
		}
	}
}

func TestFaixasDoArt109(t *testing.T) {
	casos := []struct {
		fato           string
		anos, mes, dia int
		prazo          string
	}{
		{"2015-01-01", 0, 11, 29, "3 anos"},
		{"2010-05-05", 0, 6, 0, "2 anos"},
		{"2010-05-06", 0, 6, 0, "3 anos"},
		{"2015-01-01", 1, 0, 0, "4 anos"},
		{"2015-01-01", 2, 0, 0, "4 anos"},
		{"2015-01-01", 2, 0, 1, "8 anos"},
		{"2015-01-01", 4, 0, 0, "8 anos"},
		{"2015-01-01", 4, 1, 0, "12 anos"},
		{"2015-01-01", 8, 0, 0, "12 anos"},
		{"2015-01-01", 8, 0, 1, "16 anos"},
		{"2015-01-01", 12, 0, 0, "16 anos"},
		{"2015-01-01", 12, 1, 0, "20 anos"},
		{"2015-01-01", 30, 0, 0, "20 anos"},
	}
	for _, c := range casos {
		r := calcular(t, form(map[string]any{"dataFato": c.fato, "penaMaximaAnos": c.anos,
			"penaMaximaMeses": c.mes, "penaMaximaDias": c.dia}))
		if got := prazoDe(t, r, nomeAbstrata); got != c.prazo {
			t.Errorf("%da%dm%dd (fato %s) = %s, quer %s", c.anos, c.mes, c.dia, c.fato, got, c.prazo)
		}
	}
}

func TestReducaoPelaIdade(t *testing.T) {
	base := map[string]any{"penaMaximaAnos": 4, "dataFato": "2025-08-01"}
	casos := []struct {
		nome  string
		extra map[string]any
		prazo string
	}{
		{"menor de 21 no fato", map[string]any{"dataNascimentoReu": "2004-08-02"}, "4 anos"},
		{"21 anos no dia do fato", map[string]any{"dataNascimentoReu": "2004-08-01"}, "8 anos"},
		{"maior de 70 na sentença", map[string]any{"dataNascimentoReu": "1955-01-01", "dataRecebimentoDenuncia": "2025-09-01",
			"dataSentenca": "2026-01-01", "penaAplicadaAnos": 2}, "4 anos"},
		{"69 anos na sentença", map[string]any{"dataNascimentoReu": "1956-06-01", "dataRecebimentoDenuncia": "2025-09-01",
			"dataSentenca": "2026-01-01", "penaAplicadaAnos": 2}, "8 anos"},
		{"Lei 15.160: violência sexual contra a mulher", map[string]any{"dataNascimentoReu": "2006-01-01",
			"violenciaSexualMulher": true}, "8 anos"},
		{"Lei 15.160 não retroage", map[string]any{"dataNascimentoReu": "2006-01-01", "violenciaSexualMulher": true,
			"dataFato": "2025-07-03"}, "4 anos"},
		{"vigência da Lei 15.160", map[string]any{"dataNascimentoReu": "2006-01-01", "violenciaSexualMulher": true,
			"dataFato": "2025-07-04"}, "8 anos"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := prazoDe(t, calcular(t, form(base, c.extra)), nomeAbstrata); got != c.prazo {
				t.Errorf("prazo = %s, quer %s", got, c.prazo)
			}
		})
	}
}
