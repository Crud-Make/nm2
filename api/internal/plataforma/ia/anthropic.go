package ia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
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

// Chaveiro entrega a chave em uso a cada chamada, para a troca pela tela valer sem reiniciar (spec 025), e recebe o
// status de cada resposta do provedor: quem decide o que ele diz da chave é o chaveiro.
type Chaveiro interface {
	Chave(ctx context.Context) string
	Resultado(status int)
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
	resposta, err := a.continuar(ctx, chave, p)
	if err != nil {
		return Resposta{}, err
	}
	return ler(p.Modelo, resposta)
}

// chamar monta, codifica e envia um pedido só.
func (a *Anthropic) chamar(ctx context.Context, chave string, p Pedido) (corpoResposta, error) {
	corpo, err := montar(p)
	if err != nil {
		return corpoResposta{}, err
	}
	if parcial := parcialDe(ctx); parcial != nil {
		corpo.Stream = true
		bruto, err := json.Marshal(corpo)
		if err != nil {
			return corpoResposta{}, fmt.Errorf("ia: codificar pedido: %w", err)
		}
		r, err := a.enviarStream(ctx, chave, bruto, parcial)
		if err == nil || ctx.Err() != nil {
			return r, err
		}
		slog.WarnContext(ctx, "ia: stream falhou, caindo na chamada inteira", "erro", err)
		corpo.Stream = false
	}
	bruto, err := json.Marshal(corpo)
	if err != nil {
		return corpoResposta{}, fmt.Errorf("ia: codificar pedido: %w", err)
	}
	return a.enviar(ctx, chave, bruto)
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
	a.chave.Resultado(resp.StatusCode)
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
	case status == http.StatusBadRequest && pesquisaWebDesligada(e.Error.Type, e.Error.Message):
		return fmt.Errorf("%w: %w", ErrPesquisaWebDesligada, detalhe)
	default:
		return fmt.Errorf("ia: pedido recusado pela API: %w", detalhe)
	}
}
