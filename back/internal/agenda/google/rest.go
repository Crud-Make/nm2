package google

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

// Agenda é a sessão REST de um tenant com o token dele.
type Agenda struct {
	http   *http.Client
	api    string
	espera time.Duration
}

type erroGoogle struct {
	Error struct {
		Errors []struct {
			Reason string `json:"reason"`
		} `json:"errors"`
	} `json:"error"`
}

// resposta é o status e o corpo já lidos; o corpo fecha dentro de enviar.
type resposta struct {
	status int
	corpo  []byte
}

// chamar faz a requisição com backoff curto para cota, até 3 tentativas.
func (a *Agenda) chamar(ctx context.Context, metodo, caminho string, entrada any) (resposta, error) {
	var corpo []byte
	if entrada != nil {
		b, err := json.Marshal(entrada)
		if err != nil {
			return resposta{}, fmt.Errorf("serializar %s %s: %w", metodo, caminho, err)
		}
		corpo = b
	}
	espera := a.espera
	for i := 1; ; i++ {
		r, err := a.enviar(ctx, metodo, caminho, corpo)
		if err != nil || !limitado(r) {
			return r, err
		}
		if i == tentativas {
			return r, fmt.Errorf("%s %s: cota do google esgotada: %w", metodo, caminho, ErrIndisponivel)
		}
		if err := dormir(ctx, espera); err != nil {
			return r, err
		}
		espera *= 2
	}
}

func (a *Agenda) enviar(ctx context.Context, metodo, caminho string, corpo []byte) (resposta, error) {
	req, err := http.NewRequestWithContext(ctx, metodo, a.api+caminho, bytes.NewReader(corpo))
	if err != nil {
		return resposta{}, fmt.Errorf("montar %s %s: %w", metodo, caminho, err)
	}
	if corpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := a.http.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return resposta{}, fmt.Errorf("%s %s: %w", metodo, caminho, err)
		}
		if e := traduzirOAuth(err, metodo+" "+caminho); errors.Is(e, ErrRevogado) {
			return resposta{}, e
		}
		return resposta{}, fmt.Errorf("%s %s: %w: %w", metodo, caminho, ErrIndisponivel, err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return resposta{}, fmt.Errorf("ler %s %s: %w: %w", metodo, caminho, ErrIndisponivel, err)
	}
	if res.StatusCode >= 500 {
		return resposta{}, fmt.Errorf("%s %s: status %d: %w", metodo, caminho, res.StatusCode, ErrIndisponivel)
	}
	return resposta{status: res.StatusCode, corpo: b}, nil
}

// limitado diz se é 429 ou 403 de cota (rateLimitExceeded, userRateLimitExceeded).
func limitado(r resposta) bool {
	if r.status == http.StatusTooManyRequests {
		return true
	}
	if r.status != http.StatusForbidden {
		return false
	}
	return motivo(r) == "rateLimitExceeded" || motivo(r) == "userRateLimitExceeded"
}

func motivo(r resposta) string {
	var e erroGoogle
	if json.Unmarshal(r.corpo, &e) != nil || len(e.Error.Errors) == 0 {
		return ""
	}
	return e.Error.Errors[0].Reason
}

func dormir(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return fmt.Errorf("esperar cota do google: %w", ctx.Err())
	case <-t.C:
		return nil
	}
}

// decodificar exige o status esperado e lê o JSON; outro status vira erro com o status, sem o corpo.
func decodificar(r resposta, esperado int, saida any, oque string) error {
	if r.status != esperado {
		return fmt.Errorf("%s: status %d", oque, r.status)
	}
	if saida == nil {
		return nil
	}
	if err := json.Unmarshal(r.corpo, saida); err != nil {
		return fmt.Errorf("%s: ler resposta: %w", oque, err)
	}
	return nil
}
