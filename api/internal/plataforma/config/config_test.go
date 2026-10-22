package config

import (
	"strings"
	"testing"
)

func ambiente(valores map[string]string) func(string) string {
	return func(chave string) string { return valores[chave] }
}

func TestCarregar_FaltaVariavelObrigatoria(t *testing.T) {
	_, err := Carregar(ambiente(nil))
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("esperava erro citando DATABASE_URL, veio %v", err)
	}
}

func TestCarregar_EnderecoPadrao(t *testing.T) {
	c, err := Carregar(ambiente(map[string]string{"DATABASE_URL": "postgres://x"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Endereco != ":8080" {
		t.Fatalf("endereço padrão: esperava :8080, veio %q", c.Endereco)
	}
}
