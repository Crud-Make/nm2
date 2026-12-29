package ia

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// IntervaloParcial é de quanto em quanto o texto parcial sai para quem escuta.
const IntervaloParcial = 300 * time.Millisecond

// silencioStream é quanto o stream pode ficar sem mandar nada antes de ser abandonado: acima dos 20 s da resposta mais
// lenta medida em 29/12/2026, e sobra prazo para a chamada inteira nos 100 s do Caco.
const silencioStream = 25 * time.Second

// corpoVivo avisa a cada leitura que o stream ainda manda alguma coisa, keepalive incluído.
type corpoVivo struct {
	io.ReadCloser
	vivo func()
}

func (c corpoVivo) Read(p []byte) (int, error) {
	n, err := c.ReadCloser.Read(p)
	c.vivo()
	return n, err
}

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
	Indice   int             `json:"output_index"`
	Item     json.RawMessage `json:"item"`
	Response json.RawMessage `json:"response"`
	Code     string          `json:"code"`
	Message  string          `json:"message"`
}

// lerStream repassa o texto parcial e devolve o objeto response do evento final, para ler() servir igual
// (https://developers.openai.com/api/reference/resources/responses/streaming-events).
func lerStream(corpo io.Reader, parcial func(string)) ([]byte, error) {
	var texto strings.Builder
	var ultimo time.Time
	prontos := map[int]json.RawMessage{}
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
		case "response.output_item.done":
			prontos[e.Indice] = e.Item
		case "response.completed", "response.incomplete", "response.failed":
			if texto.Len() > 0 {
				parcial(texto.String())
			}
			return comItensProntos(e.Response, prontos)
		case "error":
			if SemCredito("", e.Code) {
				return nil, erroDoStatus(http.StatusTooManyRequests, erroAPI{Code: e.Code})
			}
			return nil, fmt.Errorf("%w: stream: %s: %s", ErrIndisponivel, e.Code, e.Message)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("%w: ler stream: %w", ErrIndisponivel, err)
	}
	return nil, fmt.Errorf("%w: stream terminou sem o evento final", ErrIndisponivel)
}

// comItensProntos põe no output do evento final os itens de response.output_item.done: é deles que a referência manda
// pegar o raciocínio cifrado (encrypted_content) que volta no próximo pedido. Item que não fechou fica como veio.
func comItensProntos(resposta json.RawMessage, prontos map[int]json.RawMessage) ([]byte, error) {
	var campos map[string]json.RawMessage
	if err := json.Unmarshal(resposta, &campos); err != nil {
		return nil, fmt.Errorf("ia: ler evento final do stream: %w", err)
	}
	var itens []json.RawMessage
	if err := json.Unmarshal(campos["output"], &itens); err != nil {
		return nil, fmt.Errorf("ia: ler output do stream: %w", err)
	}
	for i := range itens {
		if pronto, ok := prontos[i]; ok {
			itens[i] = pronto
		}
	}
	saida, err := json.Marshal(itens)
	if err != nil {
		return nil, fmt.Errorf("ia: juntar output do stream: %w", err)
	}
	campos["output"] = saida
	return json.Marshal(campos)
}
