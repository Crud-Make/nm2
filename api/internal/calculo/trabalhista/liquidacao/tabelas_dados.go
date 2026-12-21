package liquidacao

// Tabelas conferidas no texto oficial em 21/12/2026 (agente das fontes; trabalhista.md, "Tabelas conferidas"). Mês fora
// de toda vigência recusa o desconto com aviso (regra geral 6, cenário 28).

func inss(de, ate, fonte string, unica bool, limites ...string) tabelaINSS {
	t := tabelaINSS{de: de, ate: ate, fonte: fonte, unica: unica}
	for i := 0; i < len(limites); i += 2 {
		t.faixas = append(t.faixas, faixa{ate: rat(limites[i]), aliquota: rat(limites[i+1])})
	}
	return t
}

var tabelasINSS = []tabelaINSS{
	inss("2020-01", "2020-02", "Portaria SEPRT 914/2020 (alíquota única sobre o total)", true,
		"1830.29", "8", "3050.52", "9", "6101.06", "11"),
	inss("2020-03", "2020-12", "Portaria SEPRT 3.659/2020", false, "1045.00", "7.5", "2089.60", "9", "3134.40", "12", "6101.06", "14"),
	inss("2021-01", "2021-12", "Portaria SEPRT/ME 477/2021", false, "1100.00", "7.5", "2203.48", "9", "3305.22", "12", "6433.57", "14"),
	inss("2022-01", "2022-12", "Portaria Interministerial MTP/ME 12/2022", false,
		"1212.00", "7.5", "2427.35", "9", "3641.03", "12", "7087.22", "14"),
	inss("2023-01", "2023-04", "Portaria Interministerial MPS/MF 26/2023", false,
		"1302.00", "7.5", "2571.29", "9", "3856.94", "12", "7507.49", "14"),
	inss("2023-05", "2023-12", "Portaria Interministerial MPS/MF 27/2023, Anexo II-A", false,
		"1320.00", "7.5", "2571.29", "9", "3856.94", "12", "7507.49", "14"),
	inss("2024-01", "2024-12", "Portaria Interministerial MPS/MF 2/2024", false,
		"1412.00", "7.5", "2666.68", "9", "4000.03", "12", "7786.02", "14"),
	inss("2025-01", "2025-12", "Portaria Interministerial MPS/MF 6/2025", false,
		"1518.00", "7.5", "2793.88", "9", "4190.83", "12", "8157.41", "14"),
	inss("2026-01", "2026-12", "Portaria Interministerial MPS/MF 13/2026, art. 7º e Anexo II", false,
		"1621.00", "7.5", "2902.84", "9", "4354.27", "12", "8475.55", "14"),
}

// irrf monta a tabela mensal: só o limite da faixa isenta e as parcelas a deduzir mudam entre as vigências.
func irrf(de, ate, fonte string, redutor bool, isencao string, deduzir ...string) tabelaIRRF {
	limites := []string{isencao, "2826.65", "3751.05", "4664.68"}
	aliquotas := []string{"7.5", "15", "22.5", "27.5"}
	t := tabelaIRRF{de: de, ate: ate, fonte: fonte, redutor: redutor, dependente: rat("189.59"),
		faixas: []faixa{{ate: rat(isencao), aliquota: rat("0"), deduzir: rat("0")}}}
	for i, d := range deduzir {
		f := faixa{aliquota: rat(aliquotas[i]), deduzir: rat(d)}
		if i+1 < len(limites) {
			f.ate = rat(limites[i+1])
		}
		t.faixas = append(t.faixas, f)
	}
	return t
}

var tabelasIRRF = []tabelaIRRF{
	irrf("2015-04", "2023-04", "Lei 11.482/2007 art. 1º (red. Lei 13.149/2015)", false, "1903.98", "142.80", "354.80", "636.13", "869.36"),
	irrf("2023-05", "2024-01", "Lei 14.663/2023", false, "2112.00", "158.40", "370.40", "651.73", "884.96"),
	irrf("2024-02", "2025-04", "Lei 14.848/2024", false, "2259.20", "169.44", "381.44", "662.77", "896.00"),
	irrf("2025-05", "2025-12", "Lei 15.191/2025", false, "2428.80", "182.16", "394.16", "675.49", "908.73"),
	irrf("2026-01", "9999-12", "Lei 15.191/2025; redução do art. 3º-A da Lei 9.250 (Lei 15.270/2025)", true,
		"2428.80", "182.16", "394.16", "675.49", "908.73"),
}
