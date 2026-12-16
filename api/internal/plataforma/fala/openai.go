// Package fala é o único lugar que chama o provedor de texto para voz (spec 079; decisão 018, como a transcrição).
package fala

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

// Modelo e voz da fala do Caco (https://platform.openai.com/docs/api-reference/audio/createSpeech, conferido em
// 16/12/2026; o modelo está marcado para desligar em 06/01/2027 e a troca vira spec).
const (
	Modelo = "gpt-4o-mini-tts"
	Voz    = "ash"
)

// Instrucoes dão o jeito do Caco: sertanejo nordestino acolhedor, sem caricatura.
const Instrucoes = "Fale em português do Brasil com sotaque nordestino do sertão, voz masculina calorosa e firme, " +
	"ritmo tranquilo de quem conversa com a equipe do escritório. Acolhedor e simples, sem exagero nem caricatura."

// MaxTexto é o limite do campo input da API (4096 caracteres); quem chama corta antes.
const MaxTexto = 4000

// centavosPorMilCaracteres estima o gpt-4o-mini-tts (~US$ 0,015 por minuto, ~1000 caracteres por minuto falado).
const centavosPorMilCaracteres = 1.5

// PrazoChamada é o teto de uma chamada.
const PrazoChamada = 90 * time.Second

const (
	urlOpenAI   = "https://api.openai.com"
	respostaMax = 20 << 20
)

var (
	// ErrSemChave é a chave ausente ou recusada (401, 403).
	ErrSemChave = errors.New("fala: chave ausente ou recusada")
	// ErrIndisponivel é o provedor fora do ar, sobrecarregado ou lento (429, 5xx, timeout).
	ErrIndisponivel = errors.New("fala: provedor indisponível")
)

// Chaveiro entrega a chave em uso a cada chamada e recebe o status de cada resposta (o mesmo da transcrição).
type Chaveiro interface {
	Chave(ctx context.Context) string
	Resultado(status int)
}

// OpenAI chama POST /v1/audio/speech por net/http.
type OpenAI struct {
	chave   Chaveiro
	cliente *http.Client
	url     string
}

// NovoOpenAI pede a chave ao chaveiro a cada chamada; vazia, devolve ErrSemChave sem ir à rede.
func NovoOpenAI(chave Chaveiro, cliente *http.Client) *OpenAI {
	return &OpenAI{chave: chave, cliente: cliente, url: urlOpenAI}
}

// Falar devolve o mp3 do texto e o custo estimado em centavos de dólar; a chave nunca entra no erro.
func (o *OpenAI) Falar(ctx context.Context, texto string) ([]byte, float64, error) {
	chave := o.chave.Chave(ctx)
	if chave == "" {
		return nil, 0, ErrSemChave
	}
	corpo, err := json.Marshal(map[string]string{"model": Modelo, "voice": Voz, "input": texto,
		"instructions": Instrucoes, "response_format": "mp3"})
	if err != nil {
		return nil, 0, fmt.Errorf("fala: montar corpo: %w", err)
	}
	ctx, cancelar := context.WithTimeout(ctx, PrazoChamada)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.url+"/v1/audio/speech", bytes.NewReader(corpo))
	if err != nil {
		return nil, 0, fmt.Errorf("fala: montar requisição: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+chave)
	resp, err := o.cliente.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrIndisponivel, err)
	}
	defer func() { _ = resp.Body.Close() }() // só leitura
	audio, err := io.ReadAll(io.LimitReader(resp.Body, respostaMax))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: ler resposta: %w", ErrIndisponivel, err)
	}
	o.chave.Resultado(resp.StatusCode)
	switch s := resp.StatusCode; {
	case s == http.StatusOK:
		return audio, float64(len([]rune(texto))) / 1000 * centavosPorMilCaracteres, nil
	case s == http.StatusUnauthorized, s == http.StatusForbidden:
		return nil, 0, fmt.Errorf("%w: status %d", ErrSemChave, s)
	case s == http.StatusTooManyRequests, s >= 500:
		return nil, 0, fmt.Errorf("%w: status %d", ErrIndisponivel, s)
	default:
		return nil, 0, fmt.Errorf("fala: pedido recusado pela API: status %d", s)
	}
}
