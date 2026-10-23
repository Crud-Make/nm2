// Package microsoft fala com o login da Microsoft e com o Microsoft Graph (spec 004).
package microsoft

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// openid e profile trazem o id_token com o endereço da caixa; o resto é o que a leitura precisa.
const escopos = "openid profile offline_access Mail.Read"

// Cliente é um app público do Entra: só client id, sem segredo.
type Cliente struct {
	clientID string
	http     *http.Client
	login    string // base do login; o teste troca por um servidor falso
	graph    string
}

// New usa um timeout que vale para toda chamada, inclusive a leitura do corpo.
func New(clientID string) *Cliente {
	return &Cliente{
		clientID: clientID,
		http:     &http.Client{Timeout: 30 * time.Second},
		login:    "https://login.microsoftonline.com/organizations/oauth2/v2.0",
		graph:    "https://graph.microsoft.com/v1.0",
	}
}

// postar manda o formulário e decodifica o JSON em qualquer status: o login responde erro com corpo útil.
func (c *Cliente) postar(ctx context.Context, endereco string, form url.Values, destino any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endereco, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("montar pedido ao login da microsoft: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("chamar login da microsoft: %w", err)
	}
	defer func() { _ = resp.Body.Close() }() // só leitura: erro ao fechar não muda o resultado
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(destino); err != nil {
		return fmt.Errorf("ler resposta do login da microsoft (status %d): %w", resp.StatusCode, err)
	}
	return nil
}
