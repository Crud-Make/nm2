package ia

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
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

// enviarStream faz a chamada com stream:true e remonta o corpo como a resposta inteira, para ler() servir igual.
func (a *Anthropic) enviarStream(ctx context.Context, chave string, corpo []byte, parcial func(string)) (corpoResposta, error) {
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
	defer func() { _ = resp.Body.Close() }() // só leitura
	a.chave.Resultado(resp.StatusCode)
	if resp.StatusCode != http.StatusOK {
		lido, _ := io.ReadAll(io.LimitReader(resp.Body, respostaMax))
		return corpoResposta{}, erroDoStatus(resp.StatusCode, lido)
	}
	return lerStream(resp.Body, parcial)
}

type eventoStream struct {
	Type         string          `json:"type"`
	Index        int             `json:"index"`
	Message      json.RawMessage `json:"message"`
	ContentBlock map[string]any  `json:"content_block"`
	Delta        struct {
		Type        string `json:"type"`
		Text        string `json:"text"`
		PartialJSON string `json:"partial_json"`
		Thinking    string `json:"thinking"`
		Signature   string `json:"signature"`
		Citation    any    `json:"citation"`
		StopReason  string `json:"stop_reason"`
	} `json:"delta"`
	Usage json.RawMessage `json:"usage"`
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// lerStream junta os eventos SSE (message_start, content_block_*, message_delta, message_stop) no corpo inteiro.
func lerStream(corpo io.Reader, parcial func(string)) (corpoResposta, error) {
	var r corpoResposta
	var blocos []map[string]any
	entradas := map[int]*strings.Builder{}
	var texto strings.Builder
	ultimo, fim := time.Time{}, false
	sc := bufio.NewScanner(corpo)
	sc.Buffer(make([]byte, 64<<10), respostaMax)
	for sc.Scan() {
		dado, ok := strings.CutPrefix(sc.Text(), "data:")
		if !ok {
			continue
		}
		var e eventoStream
		if err := json.Unmarshal([]byte(strings.TrimSpace(dado)), &e); err != nil {
			return corpoResposta{}, fmt.Errorf("ia: ler evento do stream: %w", err)
		}
		switch e.Type {
		case "message_start":
			if err := json.Unmarshal(e.Message, &r); err != nil {
				return corpoResposta{}, fmt.Errorf("ia: ler message_start: %w", err)
			}
		case "content_block_start":
			for len(blocos) <= e.Index {
				blocos = append(blocos, nil)
			}
			blocos[e.Index] = e.ContentBlock
		case "content_block_delta":
			if e.Index >= len(blocos) || blocos[e.Index] == nil {
				return corpoResposta{}, errors.New("ia: delta de bloco não aberto")
			}
			b := blocos[e.Index]
			switch e.Delta.Type {
			case "text_delta":
				b["text"], _ = b["text"].(string)
				b["text"] = b["text"].(string) + e.Delta.Text
				texto.WriteString(e.Delta.Text)
				if parcial != nil && time.Since(ultimo) >= IntervaloParcial {
					ultimo = time.Now()
					parcial(texto.String())
				}
			case "input_json_delta":
				if entradas[e.Index] == nil {
					entradas[e.Index] = &strings.Builder{}
				}
				entradas[e.Index].WriteString(e.Delta.PartialJSON)
			case "thinking_delta":
				t, _ := b["thinking"].(string)
				b["thinking"] = t + e.Delta.Thinking
			case "signature_delta":
				b["signature"] = e.Delta.Signature
			case "citations_delta":
				c, _ := b["citations"].([]any)
				b["citations"] = append(c, e.Delta.Citation)
			}
		case "content_block_stop":
			if j := entradas[e.Index]; j != nil && j.Len() > 0 && e.Index < len(blocos) {
				blocos[e.Index]["input"] = json.RawMessage(j.String())
			}
		case "message_delta":
			r.StopReason = e.Delta.StopReason
			var u corpoResposta
			if err := json.Unmarshal([]byte(`{"usage":`+string(e.Usage)+`}`), &u); err == nil {
				r.Usage.Output = u.Usage.Output
				if u.Usage.Servidor.BuscasWeb > 0 {
					r.Usage.Servidor.BuscasWeb = u.Usage.Servidor.BuscasWeb
				}
			}
		case "message_stop":
			fim = true
		case "error":
			return corpoResposta{}, fmt.Errorf("%w: stream: %s: %s", ErrIndisponivel, e.Error.Type, e.Error.Message)
		}
	}
	if err := sc.Err(); err != nil {
		return corpoResposta{}, fmt.Errorf("%w: ler stream: %w", ErrIndisponivel, err)
	}
	if !fim {
		return corpoResposta{}, fmt.Errorf("%w: stream terminou sem message_stop", ErrIndisponivel)
	}
	if parcial != nil && texto.Len() > 0 {
		parcial(texto.String())
	}
	conteudo, err := json.Marshal(blocos)
	if err != nil {
		return corpoResposta{}, fmt.Errorf("ia: juntar conteúdo do stream: %w", err)
	}
	r.Content = conteudo
	return r, nil
}
