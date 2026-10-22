// Package config lê a configuração do ambiente na subida. Faltou variável obrigatória, o processo não sobe.
package config

import (
	"fmt"
	"strings"
)

type Config struct {
	DatabaseURL   string
	Endereco      string // endereço do HTTP, por exemplo ":8080"
	MetaAppSecret string // chave do X-Hub-Signature-256 dos webhooks da Meta
}

// Carregar recebe a função de leitura do ambiente (os.Getenv em produção) para o teste não depender do processo.
func Carregar(getenv func(string) string) (Config, error) {
	c := Config{
		DatabaseURL:   getenv("DATABASE_URL"),
		Endereco:      getenv("ENDERECO"),
		MetaAppSecret: getenv("META_APP_SECRET"),
	}
	if c.Endereco == "" {
		c.Endereco = ":8080"
	}

	var faltando []string
	if c.DatabaseURL == "" {
		faltando = append(faltando, "DATABASE_URL")
	}
	if c.MetaAppSecret == "" {
		faltando = append(faltando, "META_APP_SECRET")
	}
	if len(faltando) > 0 {
		return Config{}, fmt.Errorf("variáveis de ambiente faltando: %s", strings.Join(faltando, ", "))
	}
	return c, nil
}
