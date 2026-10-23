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
	for _, nome := range []string{"DATABASE_URL", "META_APP_SECRET", "INSTAGRAM_VERIFY_TOKEN"} {
		if err == nil || !strings.Contains(err.Error(), nome) {
			t.Fatalf("esperava erro citando %s, veio %v", nome, err)
		}
	}
}

func TestCarregar_EnderecoPadrao(t *testing.T) {
	c, err := Carregar(ambiente(map[string]string{"DATABASE_URL": "postgres://x", "META_APP_SECRET": "s", "INSTAGRAM_VERIFY_TOKEN": "v"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Endereco != ":8080" {
		t.Fatalf("endereço padrão: esperava :8080, veio %q", c.Endereco)
	}
}
