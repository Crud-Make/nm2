// Package leis é o cliente mínimo do servidor leis-mcp (spec 080): MCP por HTTP "streamable" (JSON-RPC 2.0),
// só initialize e tools/call. Sem LEIS_MCP_URL o cliente é nil e quem usa segue sem legislação.
package leis

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Prazo é o teto de cada chamada ao leis-mcp.
const Prazo = 15 * time.Second

const maxResposta = 4 << 20

// ErrFerramenta é o erro que o próprio leis-mcp devolveu (isError), ex.: norma não achada.
var ErrFerramenta = errors.New("leis-mcp: a ferramenta devolveu erro")

// Recusa é o ErrFerramenta com o texto do servidor. O Motivo pode repetir o que foi consultado: serve ao modelo, para
// corrigir a chamada, e fica fora do Error, que é o que vai ao log.
type Recusa struct{ Motivo string }

func (Recusa) Error() string { return ErrFerramenta.Error() }

// Unwrap faz errors.Is(err, ErrFerramenta) valer para a recusa.
func (Recusa) Unwrap() error { return ErrFerramenta }

// errSessaoFechada é o 404 do servidor que encerrou a sessão, o que ele faz após 30 min sem uso; pede initialize de novo.
var errSessaoFechada = errors.New("leis-mcp: sessão encerrada (404)")

// Cliente fala com um leis-mcp; seguro para uso concorrente.
type Cliente struct {
	url    string
	http   *http.Client
	mu     sync.Mutex
	pronto bool
	sessao atomic.Pointer[string]
	// ultimo é o id do último pedido; repetido na mesma sessão, o servidor troca as respostas de duas consultas juntas.
	ultimo atomic.Int64
}

// Novo devolve nil (desligado, com WARN) quando a URL está vazia.
func Novo(url string, c *http.Client) *Cliente {
	if strings.TrimSpace(url) == "" {
		slog.Warn("leis-mcp desligado: LEIS_MCP_URL vazia")
		return nil
	}
	if c == nil {
		c = &http.Client{}
	}
	return &Cliente{url: url, http: c}
}

// Chamar roda uma ferramenta do leis-mcp e devolve o texto juntado do resultado.
func (c *Cliente) Chamar(ctx context.Context, ferramenta string, args map[string]any) (string, error) {
	ctx, cancelar := context.WithTimeout(ctx, Prazo)
	defer cancelar()
	texto, err := c.tentar(ctx, ferramenta, args)
	if errors.Is(err, errSessaoFechada) { // o servidor não chegou a rodar a ferramenta: repetir uma vez é seguro
		return c.tentar(ctx, ferramenta, args)
	}
	return texto, err
}

func (c *Cliente) tentar(ctx context.Context, ferramenta string, args map[string]any) (string, error) {
	if err := c.iniciar(ctx); err != nil {
		return "", err
	}
	usada := c.sessao.Load()
	var r struct {
		Content []struct {
			Type, Text string
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := c.rpc(ctx, "tools/call", map[string]any{"name": ferramenta, "arguments": args}, &r); err != nil {
		c.mu.Lock()
		if atual := c.sessao.Load(); usada == nil || atual == nil || *usada == *atual { // outra consulta pode já ter reaberto
			c.pronto = false
		}
		c.mu.Unlock()
		return "", err
	}
	var b strings.Builder
	for _, p := range r.Content {
		if p.Type == "text" {
			b.WriteString(p.Text)
		}
	}
	if r.IsError {
		return "", Recusa{Motivo: b.String()}
	}
	return b.String(), nil
}

func (c *Cliente) iniciar(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.pronto {
		return nil
	}
	c.sessao.Store(nil)
	err := c.rpc(ctx, "initialize", map[string]any{
		"protocolVersion": "2025-06-18", "capabilities": map[string]any{},
		"clientInfo": map[string]string{"name": "nm2", "version": "1"},
	}, nil)
	if err != nil {
		return err
	}
	if err := c.enviar(ctx, map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}, nil); err != nil {
		return err
	}
	c.pronto = true
	return nil
}

func (c *Cliente) rpc(ctx context.Context, metodo string, params any, saida any) error {
	var r struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {       // sem o message, que na validação do MCP repete os argumentos
			Code int `json:"code"`
		} `json:"error"`
	}
	if err := c.enviar(ctx, map[string]any{"jsonrpc": "2.0", "id": c.ultimo.Add(1), "method": metodo, "params": params}, &r); err != nil {
		return err
	}
	if r.Error != nil {
		return fmt.Errorf("leis-mcp %s: erro %d", metodo, r.Error.Code)
	}
	if saida == nil {
		return nil
	}
	if err := json.Unmarshal(r.Result, saida); err != nil {
		return fmt.Errorf("leis-mcp %s: ler resultado: %w", metodo, err)
	}
	return nil
}

// enviar faz o POST; a resposta vem em JSON ou num stream SSE (usa o primeiro "data:" com JSON).
func (c *Cliente) enviar(ctx context.Context, msg any, saida any) error {
	corpo, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("leis-mcp: montar pedido: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(corpo))
	if err != nil {
		return fmt.Errorf("leis-mcp: pedido: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if id := c.sessao.Load(); id != nil {
		req.Header.Set("Mcp-Session-Id", *id)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("leis-mcp: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if s := resp.Header.Get("Mcp-Session-Id"); s != "" {
		c.sessao.Store(&s)
	}
	if resp.StatusCode == http.StatusNotFound && req.Header.Get("Mcp-Session-Id") != "" {
		return errSessaoFechada
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("leis-mcp: status %d", resp.StatusCode)
	}
	if saida == nil {
		return nil
	}
	dados, err := io.ReadAll(io.LimitReader(resp.Body, maxResposta))
	if err != nil {
		return fmt.Errorf("leis-mcp: ler resposta: %w", err)
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		dados = primeiroEvento(dados)
	}
	if err := json.Unmarshal(dados, saida); err != nil {
		return fmt.Errorf("leis-mcp: resposta: %w", err)
	}
	return nil
}

func primeiroEvento(b []byte) []byte {
	s := bufio.NewScanner(bytes.NewReader(b))
	s.Buffer(make([]byte, 0, 64<<10), maxResposta)
	var dados []byte
	for s.Scan() {
		linha := s.Bytes()
		if d, ok := bytes.CutPrefix(linha, []byte("data:")); ok {
			dados = append(dados, bytes.TrimSpace(d)...)
			continue
		}
		if len(bytes.TrimSpace(linha)) == 0 && len(dados) > 0 {
			return dados
		}
	}
	return dados
}
