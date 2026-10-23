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
