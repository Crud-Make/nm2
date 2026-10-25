package ia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// PrazoChamada é o teto de uma chamada ao modelo (spec 018); respeita também o prazo do ctx de quem chama.
const PrazoChamada = 120 * time.Second

const (
	urlAnthropic = "https://api.anthropic.com"
	// versaoAPI é o anthropic-version atual (skill claude-api, curl/examples.md); nela temperature e top_p dão 400.
	versaoAPI   = "2026-10-21"
	respostaMax = 8 << 20
)

// Anthropic chama a Messages API da Anthropic por net/http (decisão 010).
type Anthropic struct {
	chave   string
	cliente *http.Client
	url     string
}

// NovoAnthropic recebe a ANTHROPIC_API_KEY; vazia, toda chamada devolve ErrChaveRecusada sem ir à rede.
func NovoAnthropic(chave string, cliente *http.Client) *Anthropic {
	return &Anthropic{chave: chave, cliente: cliente, url: urlAnthropic}
}

// Conversar faz uma chamada ao modelo; a chave nunca entra no erro nem no log.
func (a *Anthropic) Conversar(ctx context.Context, p Pedido) (Resposta, error) {
	if a.chave == "" {
		return Resposta{}, ErrChaveRecusada
	}
	if _, ok := precos[p.Modelo]; !ok {
		return Resposta{}, fmt.Errorf("ia: modelo sem preço conhecido %q", p.Modelo)
	}
	if p.MaxTokens <= 0 {
		return Resposta{}, errors.New("ia: MaxTokens precisa ser positivo")
	}
	corpo, err := montar(p)
	if err != nil {
		return Resposta{}, err
	}
	bruto, err := json.Marshal(corpo)
	if err != nil {
		return Resposta{}, fmt.Errorf("ia: codificar pedido: %w", err)
	}
	resposta, err := a.enviar(ctx, bruto)
	if err != nil {
		return Resposta{}, err
	}
	return ler(p.Modelo, resposta)
}

func (a *Anthropic) enviar(ctx context.Context, corpo []byte) (corpoResposta, error) {
	ctx, cancelar := context.WithTimeout(ctx, PrazoChamada)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.url+"/v1/messages", bytes.NewReader(corpo))
	if err != nil {
		return corpoResposta{}, fmt.Errorf("ia: montar requisição: %w", err)
	}
	req.Header.Set("content-type", "application/json")
	req.Header.Set("x-api-key", a.chave)
	req.Header.Set("anthropic-version", versaoAPI)
	resp, err := a.cliente.Do(req)
	if err != nil {
		return corpoResposta{}, fmt.Errorf("%w: %w", ErrIndisponivel, err)
	}
	defer func() { _ = resp.Body.Close() }() // só leitura: erro ao fechar não muda o resultado
	lido, err := io.ReadAll(io.LimitReader(resp.Body, respostaMax))
	if err != nil {
		return corpoResposta{}, fmt.Errorf("%w: ler resposta: %w", ErrIndisponivel, err)
	}
	if err := erroDoStatus(resp.StatusCode, lido); err != nil {
		return corpoResposta{}, err
	}
	var r corpoResposta
	if err := json.Unmarshal(lido, &r); err != nil {
		return corpoResposta{}, fmt.Errorf("ia: ler resposta: %w", err)
	}
	return r, nil
}

// erroDoStatus segue a tabela de erros da skill claude-api (shared/error-codes.md).
func erroDoStatus(status int, corpo []byte) error {
	if status == http.StatusOK {
		return nil
	}
	var e struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(corpo, &e) // corpo fora do formato: o status basta
	detalhe := fmt.Errorf("status %d %s: %s", status, e.Error.Type, e.Error.Message)
	switch {
	case status == http.StatusUnauthorized, status == http.StatusPaymentRequired, status == http.StatusForbidden:
		return fmt.Errorf("%w: %w", ErrChaveRecusada, detalhe)
	case status == http.StatusRequestTimeout, status == http.StatusTooManyRequests, status >= 500:
		return fmt.Errorf("%w: %w", ErrIndisponivel, detalhe)
	default:
		return fmt.Errorf("ia: pedido recusado pela API: %w", detalhe)
	}
}
