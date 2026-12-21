package config

import (
	"bytes"
	"encoding/base64"
	"maps"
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

func TestExigirServidor(t *testing.T) {
	err := (Config{ChaveCifra: "c"}).ExigirServidor()
	if err == nil || !strings.Contains(err.Error(), "API_URL_PUBLICA, MIDIA_CHAVE_URL, MIDIA_DIR") {
		t.Errorf("ExigirServidor incompleto = %v, quero erro citando as três", err)
	}
	completo := Config{ChaveCifra: "c", MidiaDir: "/m", MidiaChaveURL: "k", APIURLPublica: "https://x"}
	if err := completo.ExigirServidor(); err != nil {
		t.Errorf("ExigirServidor completo = %v, quero nil", err)
	}
}

func TestCarregar_URLPublicaSemBarra(t *testing.T) {
	c, err := Carregar(ambiente(map[string]string{"DATABASE_URL": "postgres://x", "META_APP_SECRET": "s",
		"INSTAGRAM_VERIFY_TOKEN": "v", "INSTAGRAM_APP_SECRET": "i", "API_URL_PUBLICA": "https://api.exemplo.com/"}))
	if err != nil || c.APIURLPublica != "https://api.exemplo.com" {
		t.Errorf("APIURLPublica = %q (%v), quero sem a barra", c.APIURLPublica, err)
	}
}

func TestCarregar_ChaveAnthropicOpcional(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "META_APP_SECRET": "s", "INSTAGRAM_VERIFY_TOKEN": "v", "INSTAGRAM_APP_SECRET": "i"}
	if c, err := Carregar(ambiente(base)); err != nil || c.AnthropicAPIKey != "" {
		t.Errorf("Carregar sem ANTHROPIC_API_KEY = %q (%v), quero vazia e sem erro", c.AnthropicAPIKey, err)
	}
	base["ANTHROPIC_API_KEY"] = "k"
	if c, err := Carregar(ambiente(base)); err != nil || c.AnthropicAPIKey != "k" {
		t.Errorf("AnthropicAPIKey = %q (%v), quero %q", c.AnthropicAPIKey, err, "k")
	}
}

func TestCarregar_TetoIA(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "META_APP_SECRET": "s", "INSTAGRAM_VERIFY_TOKEN": "v", "INSTAGRAM_APP_SECRET": "i"}
	for valor, quero := range map[string]float64{"": 50, "0": 0, "120.5": 120.5} {
		base["IA_TETO_MENSAL_DOLARES"] = valor
		if c, err := Carregar(ambiente(base)); err != nil || c.IATetoMensalDolares != quero {
			t.Errorf("IA_TETO_MENSAL_DOLARES=%q: %v (%v), quero %v", valor, c.IATetoMensalDolares, err, quero)
		}
	}
	for _, valor := range []string{"-1", "abc", "NaN", "Inf"} {
		base["IA_TETO_MENSAL_DOLARES"] = valor
		if _, err := Carregar(ambiente(base)); err == nil {
			t.Errorf("IA_TETO_MENSAL_DOLARES=%q subiu, quero erro", valor)
		}
	}
}

// A chave do MinutoNM é outra: a do agente não vale para as minutas (spec 019, item 19).
func TestCarregar_ChaveDasMinutasSeparada(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "META_APP_SECRET": "s", "INSTAGRAM_VERIFY_TOKEN": "v",
		"INSTAGRAM_APP_SECRET": "i", "ANTHROPIC_API_KEY": "agente"}
	if c, err := Carregar(ambiente(base)); err != nil || c.MinutasAPIKey != "" {
		t.Errorf("MinutasAPIKey sem MINUTAS_ANTHROPIC_API_KEY = %q (%v), quero vazia", c.MinutasAPIKey, err)
	}
	base["MINUTAS_ANTHROPIC_API_KEY"] = "minutas"
	if c, err := Carregar(ambiente(base)); err != nil || c.MinutasAPIKey != "minutas" || c.AnthropicAPIKey != "agente" {
		t.Errorf("chaves = %q/%q (%v), quero agente/minutas", c.AnthropicAPIKey, c.MinutasAPIKey, err)
	}
}

func TestCarregar_DonosPlataforma(t *testing.T) {
	c, err := Carregar(ambiente(map[string]string{"DATABASE_URL": "postgres://x", "META_APP_SECRET": "s",
		"INSTAGRAM_VERIFY_TOKEN": "v", "INSTAGRAM_APP_SECRET": "i", "DONOS_PLATAFORMA": " a@x.com, ,b@x.com "}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(c.DonosPlataforma, "|") != "a@x.com|b@x.com" {
		t.Errorf("DonosPlataforma = %q, quero [a@x.com b@x.com]", c.DonosPlataforma)
	}
}

func TestExigirCPF(t *testing.T) {
	if err := (Config{}).ExigirCPF(); err == nil || !strings.Contains(err.Error(), "CPF_CHAVE") {
		t.Errorf("ExigirCPF sem chave = %v, quero erro citando CPF_CHAVE", err)
	}
	c, err := Carregar(ambiente(map[string]string{
		"DATABASE_URL": "postgres://x", "META_APP_SECRET": "s", "INSTAGRAM_VERIFY_TOKEN": "v", "INSTAGRAM_APP_SECRET": "i", "CPF_CHAVE": "k",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.CPFChave != "k" || c.ExigirCPF() != nil {
		t.Errorf("CPFChave = %q, ExigirCPF = %v; quero \"k\" e nil", c.CPFChave, c.ExigirCPF())
	}
}

func TestCarregar_LoginRapidoEmail(t *testing.T) {
	c, err := Carregar(ambiente(map[string]string{"DATABASE_URL": "postgres://x", "META_APP_SECRET": "s",
		"INSTAGRAM_VERIFY_TOKEN": "v", "INSTAGRAM_APP_SECRET": "i", "LOGIN_RAPIDO_EMAIL": "  Thiago@Teste.Local "}))
	if err != nil || c.LoginRapidoEmail != "thiago@teste.local" {
		t.Errorf("LoginRapidoEmail = %q (%v), quero thiago@teste.local", c.LoginRapidoEmail, err)
	}
}

func TestCarregar_LoginSoUsuario(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "META_APP_SECRET": "s", "INSTAGRAM_VERIFY_TOKEN": "v", "INSTAGRAM_APP_SECRET": "i"}
	c, err := Carregar(ambiente(base))
	if err != nil || len(c.LoginSoUsuario) != 0 {
		t.Errorf("sem LOGIN_SO_USUARIO = %v (%v), quero vazio", c.LoginSoUsuario, err)
	}
	base["LOGIN_SO_USUARIO"] = " Thiago : Thiago@Teste.Local , ana:ana@teste.local,"
	c, err = Carregar(ambiente(base))
	if err != nil || c.LoginSoUsuario["thiago"] != "thiago@teste.local" || c.LoginSoUsuario["ana"] != "ana@teste.local" || len(c.LoginSoUsuario) != 2 {
		t.Errorf("LoginSoUsuario = %v (%v), quero thiago e ana normalizados", c.LoginSoUsuario, err)
	}
	for _, ruim := range []string{"thiago", "thiago:", ":thiago@teste.local", "thiago:sem-arroba", "a:a@x.local,A:b@x.local"} {
		base["LOGIN_SO_USUARIO"] = ruim
		if _, err := Carregar(ambiente(base)); err == nil || !strings.Contains(err.Error(), "LOGIN_SO_USUARIO") {
			t.Errorf("LOGIN_SO_USUARIO=%q: erro = %v, quero erro citando a variável", ruim, err)
		}
	}
}

func TestCarregar_HistoricoHMACChave(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "META_APP_SECRET": "s", "INSTAGRAM_VERIFY_TOKEN": "v", "INSTAGRAM_APP_SECRET": "i"}
	b64 := func(n int, b byte) string { return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{b}, n)) }
	cifra := b64(32, 7)
	casos := []struct {
		nome, valor, erro string
	}{
		{"ausente sobe", "", ""},
		{"própria sobe", b64(32, 9), ""},
		{"igual à CHAVE_CIFRA", cifra, "igual à CHAVE_CIFRA"},
		{"mesmos bytes da CHAVE_CIFRA", " " + cifra + " ", "igual à CHAVE_CIFRA"},
		{"curta", b64(31, 9), "curta"},
		{"fora de base64", "nao-e-base64!", "inválida"},
	}
	for _, c := range casos {
		amb := maps.Clone(base)
		amb["CHAVE_CIFRA"], amb["HISTORICO_HMAC_CHAVE"] = cifra, c.valor
		cfg, err := Carregar(ambiente(amb))
		if c.erro == "" {
			if err != nil || (c.valor != "" && len(cfg.HistoricoHMACChave) != 32) || (c.valor == "" && cfg.HistoricoHMACChave != nil) {
				t.Errorf("%s: err %v, chave %d bytes", c.nome, err, len(cfg.HistoricoHMACChave))
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.erro) || strings.Contains(err.Error(), strings.TrimSpace(c.valor)) {
			t.Errorf("%s: erro %v (quero %q, sem o valor)", c.nome, err, c.erro)
		}
	}
}
