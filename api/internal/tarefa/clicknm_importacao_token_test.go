package tarefa

import (
	"strings"
	"testing"
)

func TestTokenValidoRecusaControleEVazio(t *testing.T) {
	casos := map[string]bool{
		"pk_123_ABC":                     true,
		"  pk_123  ":                     true,
		"":                               false,
		"   ":                            false,
		"pk_1\r\nX-Injetado: sim":        false,
		"pk_1\x00":                       false,
		strings.Repeat("a", 201):         false,
		"pk_" + strings.Repeat("a", 197): true,
	}
	for token, quer := range casos {
		if got := tokenValido(token); got != quer {
			t.Errorf("tokenValido(%q) = %v, quer %v", token, got, quer)
		}
	}
}
