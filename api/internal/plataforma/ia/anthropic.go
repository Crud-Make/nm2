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
	chave   Chaveiro
	cliente *http.Client
	url     string
}

// Chaveiro entrega a chave em uso a cada chamada, para a troca pela tela valer sem reiniciar (spec 025), e ouve se o
// provedor a recusou (401/403) ou aceitou.
type Chaveiro interface {
	Chave(ctx context.Context) string
	Marcar(recusada bool)
}

// NovoAnthropic pede a chave ao chaveiro a cada chamada; vazia, a chamada devolve ErrChaveRecusada sem ir à rede.
func NovoAnthropic(chave Chaveiro, cliente *http.Client) *Anthropic {
	return &Anthropic{chave: chave, cliente: cliente, url: urlAnthropic}
}

// Conversar faz uma chamada ao modelo; a chave nunca entra no erro nem no log.
func (a *Anthropic) Conversar(ctx context.Context, p Pedido) (Resposta, error) {
	chave := a.chave.Chave(ctx)
	if chave == "" {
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
	resposta, err := a.enviar(ctx, chave, bruto)
	if err != nil {
		return Resposta{}, err
	}
	return ler(p.Modelo, resposta)
}

func (a *Anthropic) enviar(ctx context.Context, chave string, corpo []byte) (corpoResposta, error) {
	ctx, cancelar := context.WithTimeout(ctx, PrazoChamada)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.url+"/v1/messages", bytes.NewReader(corpo))
	if err != nil {
		return corpoResposta{}, fmt.Errorf("ia: montar requisição: %w", err)
	}
	req.Header.Set("content-type", "application/json")
	req.Header.Set("x-api-key", chave)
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
	marcar(a.chave, resp.StatusCode)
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

// marcar conta ao chaveiro só o que diz algo da chave: 401/403 recusou, 200 aceitou; o resto não muda o estado.
func marcar(c Chaveiro, status int) {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		c.Marcar(true)
	case http.StatusOK:
		c.Marcar(false)
	}
}
