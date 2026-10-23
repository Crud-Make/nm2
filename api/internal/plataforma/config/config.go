// Package config lê o ambiente na subida; faltou variável obrigatória, o processo não sobe.
package config

import (
	"fmt"
	"strings"
)

// Config é o ambiente já validado, para nenhum pacote ler os.Getenv direto.
type Config struct {
	DatabaseURL          string
	Endereco             string // endereço do HTTP, por exemplo ":8080"
	MetaAppSecret        string // chave do X-Hub-Signature-256 dos webhooks da Meta
	InstagramVerifyToken string // o Instagram tem uma URL de webhook só por app
}

// Carregar recebe getenv injetado para o teste não depender do ambiente do processo.
func Carregar(getenv func(string) string) (Config, error) {
	c := Config{
		DatabaseURL:          getenv("DATABASE_URL"),
		Endereco:             getenv("ENDERECO"),
		MetaAppSecret:        getenv("META_APP_SECRET"),
		InstagramVerifyToken: getenv("INSTAGRAM_VERIFY_TOKEN"),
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
	if c.InstagramVerifyToken == "" {
		faltando = append(faltando, "INSTAGRAM_VERIFY_TOKEN")
	}
	if len(faltando) > 0 {
		return Config{}, fmt.Errorf("variáveis de ambiente faltando: %s", strings.Join(faltando, ", "))
	}
	return c, nil
}
