// Package transcricao é o único lugar que chama o provedor de transcrição de áudio (decisão 018).
package transcricao

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

// Modelo é o whisper-1, o mesmo do NM ONE (spec 050, "Decisões técnicas").
const Modelo = "whisper-1"

// centavosPorMinuto é o preço do whisper-1: US$ 0,006 por minuto
// (https://developers.openai.com/api/docs/models/whisper-1, conferido em 03/11/2026).
const centavosPorMinuto = 0.6

// PrazoChamada é o teto de uma chamada; 25 MB de áudio sobem e transcrevem bem abaixo disso.
const PrazoChamada = 5 * time.Minute

// AudioMaximo é o maior arquivo que o provedor aceita (https://developers.openai.com/api/docs/guides/speech-to-text: 25 MB).
const AudioMaximo = 25 << 20

const (
	urlOpenAI   = "https://api.openai.com"
	respostaMax = 8 << 20
)

var (
	// ErrSemChave é a chave ausente ou recusada (401, 403): não adianta tentar de novo.
	ErrSemChave = errors.New("transcricao: chave ausente ou recusada")
	// ErrIndisponivel é o provedor fora do ar, sobrecarregado ou lento (429, 5xx, timeout): tentar de novo depois.
	ErrIndisponivel = errors.New("transcricao: provedor indisponível")
)

// Resultado é o texto, a duração que o provedor cobrou e o custo em centavos de dólar.
type Resultado struct {
	Texto         string
	Segundos      float64
	CustoCentavos float64
}

// Chaveiro entrega a chave em uso a cada chamada (spec 025) e recebe o status de cada resposta.
type Chaveiro interface {
	Chave(ctx context.Context) string
	Resultado(status int)
}

// OpenAI chama POST /v1/audio/transcriptions por net/http
// (https://developers.openai.com/api/reference/resources/audio/subresources/transcriptions/methods/create).
type OpenAI struct {
	chave   Chaveiro
	cliente *http.Client
	url     string
}

// NovoOpenAI pede a chave ao chaveiro a cada chamada; vazia, devolve ErrSemChave sem ir à rede.
func NovoOpenAI(chave Chaveiro, cliente *http.Client) *OpenAI {
	return &OpenAI{chave: chave, cliente: cliente, url: urlOpenAI}
}

// Transcrever manda o áudio em português; a chave nunca entra no erro nem no log.
func (o *OpenAI) Transcrever(ctx context.Context, nome string, audio []byte) (Resultado, error) {
	chave := o.chave.Chave(ctx)
	if chave == "" {
		return Resultado{}, ErrSemChave
	}
	corpo, tipo, err := montar(nome, audio)
	if err != nil {
		return Resultado{}, err
	}
	ctx, cancelar := context.WithTimeout(ctx, PrazoChamada)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.url+"/v1/audio/transcriptions", corpo)
	if err != nil {
		return Resultado{}, fmt.Errorf("transcricao: montar requisição: %w", err)
	}
	req.Header.Set("Content-Type", tipo)
	req.Header.Set("Authorization", "Bearer "+chave)
	resp, err := o.cliente.Do(req)
	if err != nil {
		return Resultado{}, fmt.Errorf("%w: %w", ErrIndisponivel, err)
	}
	defer func() { _ = resp.Body.Close() }() // só leitura
	lido, err := io.ReadAll(io.LimitReader(resp.Body, respostaMax))
	if err != nil {
		return Resultado{}, fmt.Errorf("%w: ler resposta: %w", ErrIndisponivel, err)
	}
	o.chave.Resultado(resp.StatusCode)
	if err := erroDoStatus(resp.StatusCode); err != nil {
		return Resultado{}, err
	}
	return ler(lido)
}

// montar escreve o multipart: verbose_json traz a duração junto do texto.
func montar(nome string, audio []byte) (*bytes.Buffer, string, error) {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for campo, valor := range map[string]string{"model": Modelo, "language": "pt", "response_format": "verbose_json"} {
		if err := w.WriteField(campo, valor); err != nil {
			return nil, "", fmt.Errorf("transcricao: campo %s: %w", campo, err)
		}
	}
	parte, err := w.CreateFormFile("file", nome)
	if err != nil {
		return nil, "", fmt.Errorf("transcricao: arquivo: %w", err)
	}
	if _, err := parte.Write(audio); err != nil {
		return nil, "", fmt.Errorf("transcricao: arquivo: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, "", fmt.Errorf("transcricao: fechar multipart: %w", err)
	}
	return &b, w.FormDataContentType(), nil
}

func ler(lido []byte) (Resultado, error) {
	var r struct {
		Text     string  `json:"text"`
		Duration float64 `json:"duration"`
	}
	if err := json.Unmarshal(lido, &r); err != nil {
		return Resultado{}, fmt.Errorf("transcricao: ler resposta: %w", err)
	}
	return Resultado{Texto: r.Text, Segundos: r.Duration, CustoCentavos: r.Duration / 60 * centavosPorMinuto}, nil
}

// erroDoStatus separa a chave recusada (não adianta repetir) da falha temporária (o River repete).
func erroDoStatus(status int) error {
	switch {
	case status == http.StatusOK:
		return nil
	case status == http.StatusUnauthorized, status == http.StatusForbidden:
		return fmt.Errorf("%w: status %d", ErrSemChave, status)
	case status == http.StatusRequestTimeout, status == http.StatusTooManyRequests, status >= 500:
		return fmt.Errorf("%w: status %d", ErrIndisponivel, status)
	default:
		return fmt.Errorf("transcricao: pedido recusado pela API: status %d", status)
	}
}
