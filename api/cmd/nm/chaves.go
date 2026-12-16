package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
)

// montarChaves liga a Central de chaves (spec 025): a chave da tela vence a do .env, que fica como reserva.
func montarChaves(cfg config.Config, pool *pgxpool.Pool) (*chaves.Modulo, error) {
	c, err := cifra.New(cfg.ChaveCifra)
	if err != nil {
		return nil, fmt.Errorf("montar chaves: %w", err)
	}
	env := map[chaves.Provedor]string{chaves.Anthropic: cfg.AnthropicAPIKey, chaves.OpenAI: cfg.OpenAIAPIKey,
		chaves.MinutoNM: cfg.MinutasAPIKey}
	// Sem Client.Timeout: o prazo do teste da chave é por chamada, pelo contexto.
	return chaves.New(pool, c, env, &http.Client{}), nil
}

// envGoogle é o getenv dos clientes OAuth do Google: o .env, ou o client id e o secret da tela Chaves.
// shortcut: lido ao subir o servidor; a chave cadastrada pela tela vale no próximo reinício.
var envGoogle = os.Getenv
