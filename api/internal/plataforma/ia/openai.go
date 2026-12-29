package ia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// PrazoChamada é o teto de uma chamada ao modelo (spec 018); respeita também o prazo do ctx de quem chama.
const PrazoChamada = 120 * time.Second

const (
	urlOpenAI   = "https://api.openai.com"
	respostaMax = 8 << 20
)

// OpenAI chama a Responses API da OpenAI por net/http (decisão 038).
type OpenAI struct {
	chave    Chaveiro
	cliente  *http.Client
	url      string
	silencio time.Duration
	espera   time.Duration
}

// Chaveiro entrega a chave em uso a cada chamada, para a troca pela tela valer sem reiniciar (spec 025), e recebe o
// status de cada resposta do provedor (402 quando o corpo diz falta de crédito): quem decide o que ele diz da chave é o chaveiro.
type Chaveiro interface {
	Chave(ctx context.Context) string
	Resultado(status int)
}

// NovoOpenAI pede a chave ao chaveiro a cada chamada; vazia, a chamada devolve ErrChaveRecusada sem ir à rede.
func NovoOpenAI(chave Chaveiro, cliente *http.Client) *OpenAI {
	return &OpenAI{chave: chave, cliente: cliente, url: urlOpenAI, silencio: silencioStream, espera: esperaRepetir}
}

// Conversar faz uma chamada ao modelo; a chave nunca entra no erro nem no log.
func (o *OpenAI) Conversar(ctx context.Context, p Pedido) (Resposta, error) {
	chave := o.chave.Chave(ctx)
	if chave == "" {
		return Resposta{}, ErrChaveRecusada
	}
	if _, ok := precos[p.Modelo]; !ok {
		return Resposta{}, fmt.Errorf("ia: modelo sem preço conhecido %q", p.Modelo)
	}
	if p.MaxTokens <= 0 {
		return Resposta{}, errors.New("ia: MaxTokens precisa ser positivo")
	}
	corpo, err := montar(p)
	if err != nil {
		return Resposta{}, err
	}
	if parcial := parcialDe(ctx); parcial != nil {
		corpo.Stream = true
		r, err := o.chamar(ctx, chave, corpo, func(texto string) { parcial(semMarcaInterna(texto)) })
		if err == nil || errors.Is(err, ErrRecusado) || ctx.Err() != nil {
			return r, err
		}
		slog.WarnContext(ctx, "ia: stream falhou, caindo na chamada inteira", "erro", err)
		corpo.Stream = false
	}
	return o.chamarInteira(ctx, chave, corpo)
}

func (o *OpenAI) chamar(ctx context.Context, chave string, c corpoPedido, parcial func(string)) (Resposta, error) {
	corpo, err := json.Marshal(c)
	if err != nil {
		return Resposta{}, fmt.Errorf("ia: codificar pedido: %w", err)
	}
	lido, err := o.enviar(ctx, chave, corpo, parcial)
	if err != nil {
		return Resposta{}, err
	}
	return ler(c.Model, lido)
}

// enviar devolve o objeto response inteiro; com parcial, ele vem no evento final do stream.
func (o *OpenAI) enviar(ctx context.Context, chave string, corpo []byte, parcial func(string)) ([]byte, error) {
	ctx, cancelar := context.WithTimeout(ctx, PrazoChamada)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.url+"/v1/responses", bytes.NewReader(corpo))
	if err != nil {
		return nil, fmt.Errorf("ia: montar requisição: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+chave)
	vivo := func() {}
	if parcial != nil { // sem stream nada chega até o fim: silêncio ali não diz que travou
		relogio := time.AfterFunc(o.silencio, cancelar)
		defer relogio.Stop()
		vivo = func() { relogio.Reset(o.silencio) }
	}
	resp, err := o.cliente.Do(req)
	if err != nil {
		return nil, falhaPassageira{error: fmt.Errorf("%w: %w", ErrIndisponivel, err)}
	}
	defer func() { _ = resp.Body.Close() }() // só leitura: erro ao fechar não muda o resultado
	vivo()
	resp.Body = corpoVivo{resp.Body, vivo}
	return o.receber(resp, parcial)
}

// receber lê o corpo e só então avisa o chaveiro, uma vez: a falta de crédito chega como 429, ou 200 com status failed.
func (o *OpenAI) receber(resp *http.Response, parcial func(string)) (lido []byte, err error) {
	if parcial != nil && resp.StatusCode == http.StatusOK {
		lido, err = lerStream(resp.Body, parcial)
	} else if lido, err = io.ReadAll(io.LimitReader(resp.Body, respostaMax)); err != nil {
		err = falhaPassageira{error: fmt.Errorf("%w: ler resposta: %w", ErrIndisponivel, err)}
	}
	var e struct {
		Error erroAPI `json:"error"`
	}
	_ = json.Unmarshal(lido, &e) // corpo fora do formato: o status basta
	status := resp.StatusCode
	if SemCredito(e.Error.Type, e.Error.Code) || errors.Is(err, ErrChaveRecusada) { // no stream, a falta de crédito vem no erro
		status = http.StatusPaymentRequired
	}
	o.chave.Resultado(status)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, passageira(status, resp.Header, erroDoStatus(resp.StatusCode, e.Error))
	}
	return lido, nil
}

// erroAPI é o error do corpo HTTP e o da resposta com status failed.
type erroAPI struct {
	Type    string `json:"type"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// semCredito são os códigos de crédito, cota e teto de gasto: repetir não devolve o acesso (guides/error-codes).
var semCredito = map[string]bool{
	"insufficient_quota": true, "credit_balance_exhausted": true, "organization_spend_limit_exceeded": true,
	"project_spend_limit_exceeded": true, "api_key_spend_limit_exceeded": true, "organization_usage_limit_exceeded": true,
}

// SemCredito diz se o type ou o code do erro da OpenAI é falta de crédito, e não limite de ritmo.
func SemCredito(tipo, codigo string) bool { return semCredito[tipo] || semCredito[codigo] }

// erroDoStatus segue a tabela de guides/error-codes. Falta de crédito chega como 429 e sai como 402, o status que os
// módulos leem no texto do erro para dizer "sem crédito".
func erroDoStatus(status int, e erroAPI) error {
	if SemCredito(e.Type, e.Code) {
		status = http.StatusPaymentRequired
	}
	detalhe := fmt.Sprintf("status %d %s %s", status, e.Type, e.Code)
	switch {
	case status == http.StatusUnauthorized, status == http.StatusPaymentRequired, status == http.StatusForbidden:
		return fmt.Errorf("%w: %s", ErrChaveRecusada, detalhe) // sem a Message: a do 401 repete pedaços da chave
	case status == http.StatusRequestTimeout, status == http.StatusTooManyRequests, status >= 500:
		return fmt.Errorf("%w: %s: %s", ErrIndisponivel, detalhe, e.Message)
	case status == http.StatusBadRequest && pesquisaWebDesligada(e.Type, e.Message):
		return fmt.Errorf("%w: %s: %s", ErrPesquisaWebDesligada, detalhe, e.Message)
	default:
		return fmt.Errorf("%w: %s: %s", ErrPedidoInvalido, detalhe, e.Message)
	}
}

// erroDaFalha traduz o código da resposta com status failed, que chega com HTTP 200, no status equivalente.
func erroDaFalha(e erroAPI) error {
	switch e.Code {
	case "server_error":
		return falhaPassageira{error: erroDoStatus(http.StatusInternalServerError, e)}
	case "rate_limit_exceeded":
		return erroDoStatus(http.StatusTooManyRequests, e)
	default:
		return erroDoStatus(http.StatusBadRequest, e)
	}
}
