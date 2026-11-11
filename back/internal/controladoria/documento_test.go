package controladoria

import "testing"

func TestNormalizarDocumento(t *testing.T) {
	casos := []struct {
		entrada, quero string
		ok             bool
	}{
		{"529.982.247-25", "52998224725", true},
		{"52998224725", "52998224725", true},
		{"529.982.247-26", "", false},
		{"11.222.333/0001-81", "11222333000181", true},
		{"11.222.333/0001-82", "", false},
		{"111.111.111-11", "", false},
		{"1234", "", false},
		{"529a98224725", "", false},
	}
	for _, c := range casos {
		got, ok := NormalizarDocumento(c.entrada)
		if ok != c.ok || (ok && got != c.quero) {
			t.Errorf("NormalizarDocumento(%q) = %q %v, quero %q %v", c.entrada, got, ok, c.quero, c.ok)
		}
	}
}
