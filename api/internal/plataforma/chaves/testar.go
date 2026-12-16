package chaves

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// prazoTeste é o teto do teste da chave no provedor; a listagem de modelos responde em menos de um segundo.
const prazoTeste = 10 * time.Second

var (
	// ErrRecusada é o provedor dizendo 401 ou 403 à chave nova: 422, a anterior segue valendo (cenário 3).
	ErrRecusada = errors.New("chaves: o provedor recusou a chave")
	// ErrIndisponivel é rede, timeout ou status inesperado no teste: 503, nada gravado (cenário 4).
	ErrIndisponivel = errors.New("chaves: não deu para testar agora")
)

// testador confere a chave no provedor antes de gravar; o teste troca por um httptest.
type testador interface {
	Testar(ctx context.Context, p Provedor, chave string) error
}

// provedorHTTP lista os modelos, a chamada mais barata que exige a chave:
// Anthropic GET /v1/models (https://platform.claude.com/docs/en/api/models/list) e
// OpenAI GET /v1/models (https://platform.openai.com/docs/api-reference/models/list), conferidas em 28/10/2026.
type provedorHTTP struct {
	cliente *http.Client
	base    map[Provedor]string
}

func novoProvedorHTTP(cliente *http.Client) provedorHTTP {
	return provedorHTTP{cliente: cliente, base: map[Provedor]string{
		Anthropic: "https://api.anthropic.com", OpenAI: "https://api.openai.com", MinutoNM: "https://api.anthropic.com",
	}}
}

// Testar nunca põe a chave no erro: só o status do provedor.
func (t provedorHTTP) Testar(ctx context.Context, p Provedor, chave string) error {
	if p == GoogleClientID || p == GoogleClientSecret {
		return nil // o par só se confere no consentimento do Google: não há chamada que teste um dos dois sozinho
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoTeste)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.base[p]+"/v1/models?limit=1", nil)
	if err != nil {
		return fmt.Errorf("chaves: montar teste: %w", err)
	}
	if p == Anthropic || p == MinutoNM {
		req.Header.Set("x-api-key", chave)
		req.Header.Set("anthropic-version", "2023-06-01")
	} else {
		req.Header.Set("Authorization", "Bearer "+chave)
	}
	resp, err := t.cliente.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrIndisponivel, err)
	}
	defer func() { _ = resp.Body.Close() }()                     // só o status importa
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16)) // esvazia para reaproveitar a conexão
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrRecusada
	default:
		return fmt.Errorf("%w: status %d", ErrIndisponivel, resp.StatusCode)
	}
}
