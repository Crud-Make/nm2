package midia

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Config é o que a mídia lê do ambiente (decisão 008).
type Config struct {
	Dir        string // MIDIA_DIR
	ChaveURL   []byte // MIDIA_CHAVE_URL: HMAC da rota pública
	URLPublica string // API_URL_PUBLICA, sem barra no fim
}

// Modulo é o ponto de entrada da mídia: o main o monta e liga as rotas e o worker.
type Modulo struct {
	pool       *pgxpool.Pool
	arquivos   armazem
	chave      []byte
	urlPublica string
}

// New falha na subida se o diretório não for gravável ou faltar a chave da rota pública.
func New(pool *pgxpool.Pool, c Config) (*Modulo, error) {
	if len(c.ChaveURL) < 32 {
		return nil, errors.New("MIDIA_CHAVE_URL precisa de 32 bytes")
	}
	if c.URLPublica == "" {
		return nil, errors.New("API_URL_PUBLICA vazia")
	}
	d, err := abrirDisco(c.Dir)
	if err != nil {
		return nil, fmt.Errorf("midia: %w", err)
	}
	return &Modulo{pool: pool, arquivos: d, chave: c.ChaveURL, urlPublica: strings.TrimSuffix(c.URLPublica, "/")}, nil
}

// Pronto é a checagem do /readyz: o diretório de mídia aceita escrita.
func (m *Modulo) Pronto(_ context.Context) error {
	return m.arquivos.Pronto()
}
