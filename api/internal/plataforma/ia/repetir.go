package ia

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

const (
	// esperaRepetir é a espera sem Retry-After: a referência pede só "brief wait" no 500 (guides/error-codes).
	esperaRepetir = time.Second
	// esperaMax é a maior espera que vale segurar quem está na tela; acima dela o erro volta na hora.
	esperaMax = 10 * time.Second
)

// falhaPassageira é o erro que a referência manda repetir; espera é a que o provedor disse (zero: a do cliente).
type falhaPassageira struct {
	error
	espera time.Duration
}

func (f falhaPassageira) Unwrap() error { return f.error }

// passageira marca o 5xx e o 429 de ritmo que diz a espera, como manda guides/error-codes; o resto volta como veio.
// Retry-After em data HTTP conta como espera não dita.
func passageira(status int, h http.Header, err error) error {
	espera, semEspera := time.ParseDuration(h.Get("Retry-After-Ms") + "ms")
	if semEspera != nil {
		espera, semEspera = time.ParseDuration(h.Get("Retry-After") + "s")
	}
	ritmo := status == http.StatusTooManyRequests && semEspera == nil
	if status < 500 && !ritmo || h.Get("X-Should-Retry") == "false" {
		return err
	}
	return falhaPassageira{err, espera}
}

// chamarInteira faz a chamada sem stream e repete uma vez a falha passageira. Prazo vencido não repete: o provedor
// mudo gastaria outro PrazoChamada.
func (o *OpenAI) chamarInteira(ctx context.Context, chave string, c corpoPedido) (Resposta, error) {
	r, err := o.chamar(ctx, chave, c, nil)
	f, ok := errors.AsType[falhaPassageira](err)
	if !ok || errors.Is(err, context.DeadlineExceeded) || !aguardar(ctx, cmp.Or(f.espera, o.espera)) {
		return r, err
	}
	slog.WarnContext(ctx, "ia: falha passageira, repetindo uma vez", "erro", err)
	return o.chamar(ctx, chave, c, nil)
}

// aguardar espera d e diz se ainda cabe repetir no ctx.
func aguardar(ctx context.Context, d time.Duration) bool {
	if prazo, ok := ctx.Deadline(); d > esperaMax || ok && time.Until(prazo) <= d {
		return false
	}
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
