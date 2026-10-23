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
	if err == nil {
		t.Fatal("Carregar sem ambiente = nil, quero erro")
	}
	for _, nome := range []string{"DATABASE_URL", "META_APP_SECRET", "INSTAGRAM_VERIFY_TOKEN", "INSTAGRAM_APP_SECRET"} {
		if !strings.Contains(err.Error(), nome) {
			t.Errorf("Carregar sem ambiente = %v, quero erro citando %s", err, nome)
		}
	}
}

func TestCarregar_EnderecoPadrao(t *testing.T) {
	c, err := Carregar(ambiente(map[string]string{"DATABASE_URL": "postgres://x", "META_APP_SECRET": "s", "INSTAGRAM_VERIFY_TOKEN": "v", "INSTAGRAM_APP_SECRET": "i"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Endereco != ":8080" {
		t.Errorf("Endereco = %q, quero %q", c.Endereco, ":8080")
	}
}

func TestExigirOutlook(t *testing.T) {
	if err := (Config{ChaveCifra: "c"}).ExigirOutlook(); err == nil || !strings.Contains(err.Error(), "MICROSOFT_CLIENT_ID") {
		t.Errorf("ExigirOutlook sem client id = %v, quero erro citando MICROSOFT_CLIENT_ID", err)
	}
	if err := (Config{ChaveCifra: "c", MicrosoftClientID: "m"}).ExigirOutlook(); err != nil {
		t.Errorf("ExigirOutlook completo = %v, quero nil", err)
	}
}
