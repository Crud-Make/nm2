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

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Modelo e Dimensoes são gravados em cada versão da base; a busca só compara vetores do mesmo modelo (decisão 012).
const (
	Modelo    = "text-embedding-3-small"
	Dimensoes = 1536
)

// CentavosPorToken é o text-embedding-3-small: US$ 0,02 por milhão de tokens
// (https://developers.openai.com/api/docs/models/text-embedding-3-small, conferido em 16/12/2026).
const CentavosPorToken = 0.02 * 100 / 1e6

// PrazoChamada é o teto de uma chamada ao provedor; respeita também o prazo do ctx de quem chama.
const PrazoChamada = 60 * time.Second

// LoteMaximo fica bem abaixo do teto da API (2048 entradas e 300 mil tokens por pedido) com trechos de 1500 caracteres.
const LoteMaximo = 100

const (
	urlOpenAI   = "https://api.openai.com"
	respostaMax = 64 << 20
)

var (
	// ErrSemChave é a chave ausente, recusada (401, 403) ou sem crédito (ia.SemCredito): a fonte fica
	// sem_credencial e o job tenta de hora em hora, sem esgotar as tentativas até o crédito voltar.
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

// Chaveiro entrega a chave em uso a cada chamada, para a troca pela tela valer sem reiniciar (spec 025), e recebe o
// status de cada resposta do provedor (402 quando o corpo diz falta de crédito): quem decide o que ele diz da chave é o chaveiro.
type Chaveiro interface {
	Chave(ctx context.Context) string
	Resultado(status int)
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
	envia := o.enviar
	if len(textos) == 1 {
		envia = o.enviarEmDobro
	}
	lido, err := envia(ctx, chave, bruto)
	if err != nil {
		return Resultado{}, err
	}
	return ler(lido, len(textos))
}

// PrazoSegundoPedido é quanto a pergunta da busca espera antes de pedir de novo: a API às vezes leva mais de 10 s.
var PrazoSegundoPedido = 1500 * time.Millisecond

// enviarEmDobro manda o pedido e, sem resposta no PrazoSegundoPedido, manda outro igual e fica com o primeiro que
// voltar com sucesso (pedido em dobro contra a cauda de latência); só para um texto, onde o custo é desprezível.
func (o *OpenAI) enviarEmDobro(ctx context.Context, chave string, corpo []byte) ([]byte, error) {
	ctx, cancelar := context.WithCancel(ctx)
	defer cancelar() // o pedido perdedor é cancelado
	type resposta struct {
		lido []byte
		err  error
	}
	respostas := make(chan resposta, 2)
	pedir := func() {
		lido, err := o.enviar(ctx, chave, corpo)
		respostas <- resposta{lido, err}
	}
	go pedir()
	espera := time.NewTimer(PrazoSegundoPedido)
	defer espera.Stop()
	pendentes, segundo := 1, false
	var ultimo error
	for pendentes > 0 {
		select {
		case <-espera.C:
		case r := <-respostas:
			if r.err == nil {
				return r.lido, nil
			}
			pendentes, ultimo = pendentes-1, r.err
			if errors.Is(r.err, ErrSemChave) {
				return nil, r.err
			}
		}
		if !segundo { // prazo vencido ou primeiro falhou antes dele: manda o segundo
			go pedir()
			pendentes, segundo = pendentes+1, true
		}
	}
	return nil, ultimo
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
	if resp.StatusCode == http.StatusOK {
		o.chave.Resultado(http.StatusOK)
		return lido, nil
	}
	var e struct {
		Error erroAPI `json:"error"`
	}
	_ = json.Unmarshal(lido, &e) // corpo fora do formato: o status basta
	status := resp.StatusCode
	if ia.SemCredito(e.Error.Type, e.Error.Code) {
		status = http.StatusPaymentRequired // chega como 429; 402 é o status que o chaveiro e o ia usam para falta de crédito
	}
	o.chave.Resultado(status)
	return nil, erroDoStatus(status, e.Error)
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

// erroAPI é o error do corpo, sem a Message: a do 401 repete pedaços da chave.
type erroAPI struct {
	Type string `json:"type"`
	Code string `json:"code"`
}

// erroDoStatus separa a chave recusada (não adianta repetir) da falha temporária (o River repete).
func erroDoStatus(status int, e erroAPI) error {
	detalhe := fmt.Errorf("status %d %s %s", status, e.Type, e.Code)
	switch {
	case status == http.StatusUnauthorized, status == http.StatusPaymentRequired, status == http.StatusForbidden:
		return fmt.Errorf("%w: %w", ErrSemChave, detalhe)
	case status == http.StatusRequestTimeout, status == http.StatusTooManyRequests, status >= 500:
		return fmt.Errorf("%w: %w", ErrIndisponivel, detalhe)
	default:
		return fmt.Errorf("embedding: pedido recusado pela API: %w", detalhe)
	}
}
