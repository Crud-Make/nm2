package formulario

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Captcha do formulário público (decisão 027): com captchaLigado, o token do widget é conferido no Cloudflare Turnstile
// antes das respostas. Sem token, token recusado, Turnstile fora do ar ou servidor sem a chave: 422, nada é criado.

const (
	urlTurnstile      = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	tempoTurnstile    = 5 * time.Second
	maxRespostaCaptch = 64 << 10
	tituloCaptcha     = "Confirme que você não é um robô e envie de novo"
)

// Turnstile confere o token no siteverify; o segredo vazio recusa todo formulário com captcha ligado.
type Turnstile struct {
	segredo, url string
	cliente      *http.Client
}

// NovoTurnstile recebe o TURNSTILE_SECRET_KEY (opcional: só o formulário com captcha ligado usa).
func NovoTurnstile(segredo string) Turnstile {
	return Turnstile{segredo: segredo, url: urlTurnstile, cliente: &http.Client{Timeout: tempoTurnstile}}
}

func recusaCaptcha() error {
	return &tarefa.ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: tituloCaptcha}
}

// conferir chama o siteverify com o token e o IP de quem enviou; qualquer falha é a recusa, nunca passa sem checar.
func (t Turnstile) conferir(ctx context.Context, token, ip string) error {
	if t.segredo == "" || t.cliente == nil {
		slog.ErrorContext(ctx, "tarefa: formulario_captcha_sem_chave", "motivo", "TURNSTILE_SECRET_KEY vazia com captcha ligado")
		return recusaCaptcha()
	}
	if token == "" {
		return recusaCaptcha()
	}
	ok, err := t.siteverify(ctx, token, ip)
	if err != nil {
		slog.WarnContext(ctx, "tarefa: formulario_captcha_falhou", "erro", err)
		return recusaCaptcha()
	}
	if !ok {
		return recusaCaptcha()
	}
	return nil
}

func (t Turnstile) siteverify(ctx context.Context, token, ip string) (bool, error) {
	ctx, cancelar := context.WithTimeout(ctx, tempoTurnstile)
	defer cancelar()
	corpo := url.Values{"secret": {t.segredo}, "response": {token}, "remoteip": {ip}}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, strings.NewReader(corpo))
	if err != nil {
		return false, fmt.Errorf("montar siteverify: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := t.cliente.Do(req)
	if err != nil {
		return false, fmt.Errorf("chamar siteverify: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // só leitura
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("siteverify respondeu %d", resp.StatusCode)
	}
	var r struct {
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxRespostaCaptch)).Decode(&r); err != nil {
		return false, fmt.Errorf("ler siteverify: %w", err)
	}
	return r.Success, nil
}
