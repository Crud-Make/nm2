package clickup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Códigos de erro do ClickUp que significam token ausente, revogado ou sem acesso ao workspace (docs/referencia/clickup/erros-comuns.md).
var ecodesToken = map[string]bool{
	"OAUTH_017": true, "OAUTH_019": true, "OAUTH_021": true, "OAUTH_025": true, "OAUTH_077": true,
	"OAUTH_023": true, "OAUTH_026": true, "OAUTH_027": true,
}

type corpoErro struct {
	Err   string `json:"err"`
	Ecode string `json:"ECODE"`
}

// obter faz um GET na API v2 e decodifica o JSON em destino.
func (c *Cliente) obter(ctx context.Context, caminho string, consulta url.Values, destino any) error {
	return c.obterEm(ctx, c.base, caminho, consulta, destino)
}

// obterEm é o obter com a base escolhida (a v2 ou a v3, dos Docs).
func (c *Cliente) obterEm(ctx context.Context, base, caminho string, consulta url.Values, destino any) error {
	corpo, _, err := c.pedir(ctx, base, caminho, consulta)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(corpo, destino); err != nil {
		return fmt.Errorf("clickup: decodificar %s: %w", caminho, err)
	}
	return nil
}

// pedir faz um GET em base+caminho, respeitando o limitador, e devolve o corpo e o status (0 = sem resposta).
func (c *Cliente) pedir(ctx context.Context, base, caminho string, consulta url.Values) ([]byte, int, error) {
	if err := c.esperarVez(ctx); err != nil {
		return nil, 0, err
	}
	ctx, cancelar := context.WithTimeout(ctx, timeoutPedido)
	defer cancelar()
	endereco := base + caminho
	if len(consulta) > 0 {
		endereco += "?" + consulta.Encode()
	}
	pedido, err := http.NewRequestWithContext(ctx, http.MethodGet, endereco, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("clickup: montar pedido %s: %w", caminho, err)
	}
	pedido.Header.Set("Authorization", c.token)
	pedido.Header.Set("Accept", "application/json")
	resposta, err := c.http.Do(pedido)
	if err != nil {
		return nil, 0, fmt.Errorf("clickup: GET %s: %w", caminho, semURL(err))
	}
	defer func() { _ = resposta.Body.Close() }()
	c.lerCabecalhosDeLimite(resposta.Header)
	corpo, err := io.ReadAll(io.LimitReader(resposta.Body, maxJSON))
	if err != nil {
		return nil, 0, fmt.Errorf("clickup: ler %s: %w", caminho, errors.Join(ErrForaDoAr, err))
	}
	if err := c.classificar(resposta, corpo); err != nil {
		return nil, resposta.StatusCode, fmt.Errorf("clickup: GET %s: %w", caminho, err)
	}
	return corpo, resposta.StatusCode, nil
}

// semURL troca a falha de rede por ErrForaDoAr, mantendo o contexto cancelado visível.
func semURL(err error) error {
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	return errors.Join(ErrForaDoAr, errors.Unwrap(err))
}

// classificar transforma o status e o corpo da resposta nos erros tipados do pacote.
func (c *Cliente) classificar(resposta *http.Response, corpo []byte) error {
	var detalhe corpoErro
	_ = json.Unmarshal(corpo, &detalhe) // corpo de sucesso não precisa ter err
	switch {
	case resposta.StatusCode == http.StatusUnauthorized, ecodesToken[detalhe.Ecode]:
		return ErrTokenInvalido
	case resposta.StatusCode == http.StatusTooManyRequests:
		return &ErrLimite{Reset: resetDe(resposta.Header, c.agora())}
	case resposta.StatusCode >= http.StatusInternalServerError:
		return fmt.Errorf("status %d: %w", resposta.StatusCode, ErrForaDoAr)
	case resposta.StatusCode >= http.StatusBadRequest:
		return &ErrResposta{Status: resposta.StatusCode, Codigo: detalhe.Ecode}
	}
	return nil
}

// resetDe lê X-RateLimit-Reset (Unix em segundos); sem o cabeçalho, um minuto à frente.
func resetDe(h http.Header, agora time.Time) time.Time {
	segundos, err := strconv.ParseInt(strings.TrimSpace(h.Get("X-RateLimit-Reset")), 10, 64)
	if err != nil || segundos <= 0 {
		return agora.Add(time.Minute)
	}
	return time.Unix(segundos, 0)
}

// lerCabecalhosDeLimite pausa os próximos pedidos até o reset quando sobram 5 ou menos.
func (c *Cliente) lerCabecalhosDeLimite(h http.Header) {
	restantes, err := strconv.Atoi(strings.TrimSpace(h.Get("X-RateLimit-Remaining")))
	if err != nil || restantes > minimoRestante {
		return
	}
	c.limitador.pausarAte(resetDe(h, c.agora()))
}
