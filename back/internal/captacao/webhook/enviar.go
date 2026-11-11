package webhook

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	prazoEnvio      = 10 * time.Second
	maxRespostaLida = 2048
)

// resultado é o que fica no histórico de uma tentativa.
type resultado struct {
	statusHTTP int
	duracao    time.Duration
	erro       string
}

func (r resultado) ok() bool { return r.erro == "" }

// postar faz uma tentativa; fora de 2xx é falha, e da resposta só os primeiros 2 KB são lidos.
func (m *Modulo) postar(ctx context.Context, url, idEntrega string, tentativa int, corpo []byte, segredos [][]byte) resultado {
	ctx, cancelar := context.WithTimeout(ctx, prazoEnvio)
	defer cancelar()
	inicio := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(corpo))
	if err != nil {
		return resultado{erro: "endereço inválido"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "NM2-Webhook")
	req.Header.Set("X-Webhook-Id", idEntrega)
	req.Header.Set("X-Webhook-Tentativa", strconv.Itoa(tentativa))
	req.Header.Set("X-Webhook-Assinatura", assinar(inicio.Unix(), idEntrega, corpo, segredos))
	resp, err := m.cliente.Do(req)
	if err != nil {
		return resultado{duracao: time.Since(inicio), erro: motivoDeRede(err)}
	}
	defer func() { _ = resp.Body.Close() }() // corpo já lido até o limite
	// O corpo da resposta pode ter dado pessoal: é lido até 2 KB só para liberar a conexão e descartado.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxRespostaLida))
	r := resultado{statusHTTP: resp.StatusCode, duracao: time.Since(inicio)}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		r.erro = fmt.Sprintf("o destino respondeu HTTP %d", resp.StatusCode)
	}
	return r
}

// motivoDeRede diz o porquê sem expor detalhe interno do servidor.
func motivoDeRede(err error) string {
	switch {
	case errors.Is(err, errIPProibido):
		return errIPProibido.Error()
	case errors.Is(err, context.DeadlineExceeded):
		return "sem resposta em 10 s"
	default:
		return "não foi possível conectar"
	}
}
