package fala

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Conversa por voz ao vivo (spec 081): chave efêmera da Realtime API para o navegador falar direto com a OpenAI
// por WebRTC. Fonte: https://developers.openai.com/api/reference/resources/realtime/subresources/client_secrets/methods/create
// (conferido em 16/12/2026).
const (
	ModeloAoVivo   = "gpt-realtime-2.1"
	ModeloLegenda  = "gpt-4o-transcribe" // aceita language e prompt em texto livre (doc conferida em 16/12/2026)
	validadeChave  = 600                 // segundos: a chave só abre a sessão; a sessão aberta segue depois
	prazoChaveVivo = 15 * time.Second
)

// promptLegenda orienta a transcrição: português da Bahia e o vocabulário do escritório.
const promptLegenda = "Conversa em português do Brasil, com sotaque baiano, num escritório de advocacia. " +
	"Palavras comuns: Caco, Dr. Carlos, Novaes Machado, Controladoria, Pedro, processo, prazo, audiência, INSS, CNJ, PJe, TJBA, oxe, visse."

// FerramentaAoVivo é a função declarada à sessão (type function, parâmetros em JSON Schema).
type FerramentaAoVivo struct {
	Tipo       string         `json:"type"`
	Nome       string         `json:"name"`
	Descricao  string         `json:"description"`
	Parametros map[string]any `json:"parameters"`
}

// ChaveAoVivo é o segredo efêmero (ek_...) e quando ele vence; nunca vai para o log.
type ChaveAoVivo struct {
	Valor  string
	Expira time.Time
}

// SessaoAoVivo pede POST /v1/realtime/client_secrets com o modelo, a voz do Caco, as instruções e as ferramentas.
func (o *OpenAI) SessaoAoVivo(ctx context.Context, instrucoes string, fs []FerramentaAoVivo) (ChaveAoVivo, error) {
	chave := o.chave.Chave(ctx)
	if chave == "" {
		return ChaveAoVivo{}, ErrSemChave
	}
	corpo, err := json.Marshal(map[string]any{
		"expires_after": map[string]any{"anchor": "created_at", "seconds": validadeChave},
		"session": map[string]any{"type": "realtime", "model": ModeloAoVivo, "instructions": instrucoes, "tools": fs,
			"audio": map[string]any{"output": map[string]any{"voice": Voz},
				"input": map[string]any{
					"noise_reduction": map[string]any{"type": "far_field"}, // microfone de notebook, não fone
					"transcription":   map[string]any{"model": ModeloLegenda, "language": "pt", "prompt": promptLegenda},
					"turn_detection":  map[string]any{"type": "semantic_vad", "eagerness": "auto", "interrupt_response": true, "create_response": true}, // fala por cima corta o Caco na hora
				}}},
	})
	if err != nil {
		return ChaveAoVivo{}, fmt.Errorf("fala ao vivo: montar corpo: %w", err)
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoChaveVivo)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.url+"/v1/realtime/client_secrets", bytes.NewReader(corpo))
	if err != nil {
		return ChaveAoVivo{}, fmt.Errorf("fala ao vivo: montar requisição: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+chave)
	resp, err := o.cliente.Do(req)
	if err != nil {
		return ChaveAoVivo{}, fmt.Errorf("%w: %w", ErrIndisponivel, err)
	}
	defer func() { _ = resp.Body.Close() }() // só leitura
	o.chave.Resultado(resp.StatusCode)
	switch s := resp.StatusCode; {
	case s == http.StatusUnauthorized, s == http.StatusForbidden:
		return ChaveAoVivo{}, fmt.Errorf("%w: status %d", ErrSemChave, s)
	case s == http.StatusTooManyRequests, s >= 500:
		return ChaveAoVivo{}, fmt.Errorf("%w: status %d", ErrIndisponivel, s)
	case s != http.StatusOK:
		return ChaveAoVivo{}, fmt.Errorf("fala ao vivo: pedido recusado pela API: status %d", s)
	}
	var r struct {
		Value     string `json:"value"`
		ExpiresAt int64  `json:"expires_at"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r); err != nil || r.Value == "" {
		return ChaveAoVivo{}, fmt.Errorf("%w: resposta sem chave", ErrIndisponivel)
	}
	return ChaveAoVivo{Valor: r.Value, Expira: time.Unix(r.ExpiresAt, 0).UTC()}, nil
}
