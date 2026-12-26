package ia

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// IntervaloParcial é de quanto em quanto o texto parcial sai para quem escuta.
const IntervaloParcial = 300 * time.Millisecond

type chaveParcial struct{}

// ComParcial pede stream nas chamadas feitas com este ctx: fn recebe o texto acumulado da chamada, no máximo a cada
// IntervaloParcial. Se o stream falhar, a chamada cai na resposta inteira (fn pode não ser chamada).
func ComParcial(ctx context.Context, fn func(texto string)) context.Context {
	return context.WithValue(ctx, chaveParcial{}, fn)
}

func parcialDe(ctx context.Context) func(string) {
	fn, _ := ctx.Value(chaveParcial{}).(func(string))
	return fn
}

type eventoStream struct {
	Type     string          `json:"type"`
	Delta    string          `json:"delta"`
	Response json.RawMessage `json:"response"`
	Code     string          `json:"code"`
	Message  string          `json:"message"`
}

// lerStream repassa o texto parcial e devolve o objeto response do evento final, para ler() servir igual
// (https://developers.openai.com/api/reference/resources/responses/streaming-events).
func lerStream(corpo io.Reader, parcial func(string)) ([]byte, error) {
	var texto strings.Builder
	var ultimo time.Time
	sc := bufio.NewScanner(corpo)
	sc.Buffer(make([]byte, 64<<10), respostaMax)
	for sc.Scan() {
		dado, ok := strings.CutPrefix(sc.Text(), "data:")
		if !ok {
			continue
		}
		var e eventoStream
		if err := json.Unmarshal([]byte(dado), &e); err != nil {
			return nil, fmt.Errorf("ia: ler evento do stream: %w", err)
		}
		switch e.Type {
		case "response.output_text.delta":
			texto.WriteString(e.Delta)
			if time.Since(ultimo) >= IntervaloParcial {
				ultimo = time.Now()
				parcial(texto.String())
			}
		case "response.completed", "response.incomplete", "response.failed":
			if texto.Len() > 0 {
				parcial(texto.String())
			}
			return e.Response, nil
		case "error":
			return nil, fmt.Errorf("%w: stream: %s: %s", ErrIndisponivel, e.Code, e.Message)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("%w: ler stream: %w", ErrIndisponivel, err)
	}
	return nil, fmt.Errorf("%w: stream terminou sem o evento final", ErrIndisponivel)
}
