// Package embedding é o único lugar que chama o provedor de embedding (decisão 012).
package embedding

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

// Modelo e Dimensoes são gravados em cada versão da base; a busca só compara vetores do mesmo modelo (decisão 012).
const (
	Modelo    = "text-embedding-3-small"
	Dimensoes = 1536
)

// PrazoChamada é o teto de uma chamada ao provedor; respeita também o prazo do ctx de quem chama.
const PrazoChamada = 60 * time.Second

// LoteMaximo fica bem abaixo do teto da API (2048 entradas e 300 mil tokens por pedido) com trechos de 1500 caracteres.
const LoteMaximo = 100

const (
	urlOpenAI   = "https://api.openai.com"
	respostaMax = 64 << 20
)

var (
	// ErrSemChave é a chave ausente ou recusada (401, 403): a fonte fica sem_credencial.
	ErrSemChave = errors.New("embedding: chave ausente ou recusada")
	// ErrIndisponivel é o provedor fora do ar, sobrecarregado ou lento (429, 5xx, timeout): tentar de novo depois.
	ErrIndisponivel = errors.New("embedding: provedor indisponível")
)

// Resultado traz um vetor por texto, na mesma ordem, e os tokens cobrados.
type Resultado struct {
	Vetores [][]float32
	Tokens  int
}

// OpenAI chama POST /v1/embeddings por net/http
// (https://platform.openai.com/docs/api-reference/embeddings/create, conferido no openai-openapi em 25/10/2026).
type OpenAI struct {
	chave   Chaveiro
	cliente *http.Client
	url     string
}

// Chaveiro entrega a chave em uso a cada chamada, para a troca pela tela valer sem reiniciar (spec 025), e ouve se o
// provedor a recusou (401/403) ou aceitou.
type Chaveiro interface {
	Chave(ctx context.Context) string
	Marcar(recusada bool)
}

// NovoOpenAI pede a chave ao chaveiro a cada chamada; vazia, a chamada devolve ErrSemChave sem ir à rede.
func NovoOpenAI(chave Chaveiro, cliente *http.Client) *OpenAI {
	return &OpenAI{chave: chave, cliente: cliente, url: urlOpenAI}
}

// Embedar transforma até LoteMaximo textos; a chave nunca entra no erro nem no log.
func (o *OpenAI) Embedar(ctx context.Context, textos []string) (Resultado, error) {
	chave := o.chave.Chave(ctx)
	if chave == "" {
		return Resultado{}, ErrSemChave
	}
	if len(textos) == 0 || len(textos) > LoteMaximo {
		return Resultado{}, fmt.Errorf("embedding: lote de %d textos fora de 1..%d", len(textos), LoteMaximo)
	}
	bruto, err := json.Marshal(map[string]any{"model": Modelo, "input": textos, "encoding_format": "float"})
	if err != nil {
		return Resultado{}, fmt.Errorf("embedding: codificar pedido: %w", err)
	}
	lido, err := o.enviar(ctx, chave, bruto)
	if err != nil {
		return Resultado{}, err
	}
	return ler(lido, len(textos))
}

func (o *OpenAI) enviar(ctx context.Context, chave string, corpo []byte) ([]byte, error) {
	ctx, cancelar := context.WithTimeout(ctx, PrazoChamada)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.url+"/v1/embeddings", bytes.NewReader(corpo))
	if err != nil {
		return nil, fmt.Errorf("embedding: montar requisição: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+chave)
	resp, err := o.cliente.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrIndisponivel, err)
	}
	defer func() { _ = resp.Body.Close() }() // só leitura: erro ao fechar não muda o resultado
	lido, err := io.ReadAll(io.LimitReader(resp.Body, respostaMax))
	if err != nil {
		return nil, fmt.Errorf("%w: ler resposta: %w", ErrIndisponivel, err)
	}
	marcar(o.chave, resp.StatusCode)
	if err := erroDoStatus(resp.StatusCode, lido); err != nil {
		return nil, err
	}
	return lido, nil
}

// ler confere uma posição por texto e as 1536 dimensões; fora disso o vetor não serve à busca.
func ler(lido []byte, n int) (Resultado, error) {
	var r struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
		Usage struct {
			TotalTokens int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(lido, &r); err != nil {
		return Resultado{}, fmt.Errorf("embedding: ler resposta: %w", err)
	}
	if len(r.Data) != n {
		return Resultado{}, fmt.Errorf("embedding: %d vetores para %d textos", len(r.Data), n)
	}
	vetores := make([][]float32, n)
	for _, d := range r.Data {
		if d.Index < 0 || d.Index >= n || vetores[d.Index] != nil {
			return Resultado{}, fmt.Errorf("embedding: índice %d inválido", d.Index)
		}
		if len(d.Embedding) != Dimensoes {
			return Resultado{}, fmt.Errorf("embedding: vetor com %d dimensões, quero %d", len(d.Embedding), Dimensoes)
		}
		vetores[d.Index] = d.Embedding
	}
	return Resultado{Vetores: vetores, Tokens: r.Usage.TotalTokens}, nil
}

// erroDoStatus separa a chave recusada (não adianta repetir) da falha temporária (o River repete).
func erroDoStatus(status int, corpo []byte) error {
	if status == http.StatusOK {
		return nil
	}
	var e struct {
		Error struct {
			Type string `json:"type"`
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(corpo, &e) // corpo fora do formato: o status basta
	detalhe := fmt.Errorf("status %d %s %s", status, e.Error.Type, e.Error.Code)
	switch {
	case status == http.StatusUnauthorized, status == http.StatusForbidden:
		return fmt.Errorf("%w: %w", ErrSemChave, detalhe)
	case status == http.StatusRequestTimeout, status == http.StatusTooManyRequests, status >= 500:
		return fmt.Errorf("%w: %w", ErrIndisponivel, detalhe)
	default:
		return fmt.Errorf("embedding: pedido recusado pela API: %w", detalhe)
	}
}

// marcar conta ao chaveiro só o que diz algo da chave: 401/403 recusou, 200 aceitou; o resto não muda o estado.
func marcar(c Chaveiro, status int) {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		c.Marcar(true)
	case http.StatusOK:
		c.Marcar(false)
	}
}
