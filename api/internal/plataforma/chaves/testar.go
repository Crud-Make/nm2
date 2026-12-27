package chaves

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// prazoTeste é o teto do teste inteiro da chave no provedor; a listagem de modelos responde em menos de um segundo.
const prazoTeste = 10 * time.Second

var (
	// ErrRecusada é o provedor dizendo 401 ou 403 à chave nova: 422, a anterior segue valendo (cenário 3).
	ErrRecusada = errors.New("chaves: o provedor recusou a chave")
	// ErrSemCredito é a conta sem crédito ou no teto de gasto: 422, nada gravado (cenário 12).
	ErrSemCredito = errors.New("chaves: a conta do provedor está sem crédito")
	// ErrIndisponivel é rede, timeout ou status inesperado no teste: 503, nada gravado (cenário 4).
	ErrIndisponivel = errors.New("chaves: não deu para testar agora")
)

// testador confere a chave no provedor antes de gravar; o teste troca por um httptest.
type testador interface {
	Testar(ctx context.Context, p Provedor, chave string) error
}

// provedorHTTP lista os modelos da OpenAI, a chamada mais barata que exige a chave: GET /v1/models
// (https://platform.openai.com/docs/api-reference/models/list), conferida em 28/10/2026.
type provedorHTTP struct {
	cliente *http.Client
	base    string
}

func novoProvedorHTTP(cliente *http.Client) provedorHTTP {
	return provedorHTTP{cliente: cliente, base: "https://api.openai.com"}
}

// Testar lista os modelos e, na chave da OpenAI, gera um embedding mínimo: a listagem passa sem crédito (cenário 12).
func (t provedorHTTP) Testar(ctx context.Context, p Provedor, chave string) error {
	if p == GoogleClientID || p == GoogleClientSecret {
		return nil // o par só se confere no consentimento do Google: não há chamada que teste um dos dois sozinho
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoTeste)
	defer cancelar()
	if err := t.chamar(ctx, http.MethodGet, "/v1/models", "", chave); err != nil || p != OpenAI {
		return err
	}
	return t.chamar(ctx, http.MethodPost, "/v1/embeddings", `{"model":"`+embedding.Modelo+`","input":"ok"}`, chave)
}

// chamar nunca põe no erro a chave nem a mensagem do provedor (que pode repeti-la): só o status.
func (t provedorHTTP) chamar(ctx context.Context, metodo, caminho, corpo, chave string) error {
	req, err := http.NewRequestWithContext(ctx, metodo, t.base+caminho, strings.NewReader(corpo))
	if err != nil {
		return fmt.Errorf("chaves: montar teste: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+chave)
	resp, err := t.cliente.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrIndisponivel, err)
	}
	defer func() { _ = resp.Body.Close() }()                // só o status e o código do erro importam
	lido, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16)) // corpo cortado: o status basta
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	var e struct {
		Error struct {
			Type string `json:"type"`
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(lido, &e) // corpo fora do formato: o status basta
	switch {
	case ia.SemCredito(e.Error.Type, e.Error.Code):
		return ErrSemCredito
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		return ErrRecusada
	default:
		return fmt.Errorf("%w: status %d", ErrIndisponivel, resp.StatusCode)
	}
}
