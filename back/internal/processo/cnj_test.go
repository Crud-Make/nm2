package processo

import "testing"

func TestExtrairCNJ(t *testing.T) {
	casos := []struct {
		nome, texto, quero string
	}{
		{"com máscara", "Intimação no processo 0001234-71.2024.8.26.0100 publicada", "00012347120248260100"},
		{"sem máscara", "Processo nº 50012341720234047100.", "50012341720234047100"},
		{"no início e no fim", "0000001-29.2025.5.02.0001", "00000012920255020001"},
		{"dígito verificador errado", "Processo 0001234-72.2024.8.26.0100", ""},
		{"20 dígitos com DV errado", "pedido 12345678901234567890", ""},
		{"pedaço de número maior", "código 500123417202340471001", ""},
		{"o primeiro válido vence", "0001234-72.2024.8.26.0100 e 5001234-17.2023.4.04.7100", "50012341720234047100"},
		{"sem número", "Reunião amanhã às 10h", ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			obtido, ok := ExtrairCNJ(c.texto)
			if obtido != c.quero || ok != (c.quero != "") {
				t.Errorf("ExtrairCNJ(%q) = %q, %v; quero %q", c.texto, obtido, ok, c.quero)
			}
		})
	}
}

func TestNormalizarCNJ(t *testing.T) {
	casos := []struct{ entrada, quero string }{
		{"0001234-71.2024.8.26.0100", "00012347120248260100"},
		{"00012347120248260100", "00012347120248260100"},
		{" 0001234-71.2024.8.26.0100 ", "00012347120248260100"},
		{"0001234-72.2024.8.26.0100", ""}, // dígito verificador errado
		{"0001234-71.2024.8.26.010", ""},
		{"000123471202482601O0", ""},
	}
	for _, c := range casos {
		obtido, ok := NormalizarCNJ(c.entrada)
		if obtido != c.quero || ok != (c.quero != "") {
			t.Errorf("NormalizarCNJ(%q) = %q, %v; quero %q", c.entrada, obtido, ok, c.quero)
		}
	}
}

// Spec 026, cenário 2: J e TR do número; o que não encaixa fica vazio.
func TestTribunal(t *testing.T) {
	casos := map[string]string{
		"00012347120248260100": "TJSP",
		"50012341720234047100": "TRF4",
		"00000012920255020001": "TRT2",
		"00000012920255000001": "TST",
		"00000012920258280001": "", // TR 28 não existe
		"00000012920254070001": "", // TRF7 não existe
		"00000012920259050001": "", // não há TJM na Bahia
		"00000012920259260001": "TJM-SP",
		"00000012920256190001": "TRE-RJ",
		"00000012920253000001": "STJ",
		"0000001292025":        "",
	}
	for numero, quero := range casos {
		if got := Tribunal(numero); got != quero {
			t.Errorf("Tribunal(%s) = %q, quero %q", numero, got, quero)
		}
	}
}
