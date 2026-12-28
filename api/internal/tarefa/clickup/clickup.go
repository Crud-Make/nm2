// Package clickup é o cliente da API pública do ClickUp (v2, e v3 para a privacidade) usado pela importação (spec 055-K).
package clickup

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/midia"
)

// BaseOficial é o endereço da API v2 do ClickUp.
const BaseOficial = "https://api.clickup.com/api/v2"

const (
	timeoutPedido = 30 * time.Second
	timeoutAnexo  = 2 * time.Minute // até MaxAnexo, também em conexão lenta
	maxJSON       = 32 << 20
	// MaxAnexo é o maior anexo que BaixarAnexo aceita: o limite de midias, 100 MB (spec 100, item 13).
	MaxAnexo = midia.MaximoUpload
)

// ErrTokenInvalido diz que o ClickUp recusou o token (401 ou ECODE de token no corpo).
var ErrTokenInvalido = errors.New("clickup: token inválido")

// ErrForaDoAr diz que o ClickUp respondeu 5xx ou não foi alcançado.
var ErrForaDoAr = errors.New("clickup: fora do ar")

// ErrGrande diz que o anexo passa de MaxAnexo.
var ErrGrande = errors.New("clickup: anexo maior que 100 MB")

// ErrAnexoRecusado diz que a URL do anexo não é https para um host do ClickUp ou S3, ou aponta para rede interna.
var ErrAnexoRecusado = errors.New("clickup: url de anexo recusada")

// ErrLimite diz que o ClickUp respondeu 429; Reset é quando a janela libera.
type ErrLimite struct {
	Reset time.Time
}

func (e *ErrLimite) Error() string {
	return fmt.Sprintf("clickup: limite de taxa até %s", e.Reset.UTC().Format(time.RFC3339))
}

// ErrResposta é uma recusa do ClickUp que não é de token, limite ou queda (ex.: 404).
type ErrResposta struct {
	Status int
	Codigo string
}

func (e *ErrResposta) Error() string {
	return fmt.Sprintf("clickup: status %d (%s)", e.Status, e.Codigo)
}

// Cliente fala com a API v2 do ClickUp com um token pessoal; seguro para uso concorrente.
type Cliente struct {
	base       string
	token      string
	http       *http.Client
	anexo      *http.Client
	hostsAnexo []string
	agora      func() time.Time
	dormir     func(ctx context.Context, d time.Duration) error
	limitador  *limitador
}

// Opcao ajusta o Cliente na criação.
type Opcao func(*Cliente)

// ComRelogio troca o relógio e a espera (testes, sem dormir de verdade).
func ComRelogio(agora func() time.Time, dormir func(ctx context.Context, d time.Duration) error) Opcao {
	return func(c *Cliente) { c.agora, c.dormir = agora, dormir }
}

// ComHTTP troca o http.Client das chamadas à API.
func ComHTTP(h *http.Client) Opcao {
	return func(c *Cliente) { c.http = h }
}

// ComAnexos troca o http.Client e os sufixos de host aceitos em BaixarAnexo (o servidor falso usa).
func ComAnexos(h *http.Client, hosts ...string) Opcao {
	return func(c *Cliente) {
		if h != nil {
			c.anexo = h
		}
		c.hostsAnexo = hosts
	}
}

// Novo cria o Cliente; base vazia usa BaseOficial.
func Novo(base, token string, opcoes ...Opcao) *Cliente {
	if base == "" {
		base = BaseOficial
	}
	c := &Cliente{
		base:       base,
		token:      token,
		http:       &http.Client{Timeout: timeoutPedido},
		hostsAnexo: hostsAnexoPadrao,
		agora:      time.Now,
		dormir:     dormirDeVerdade,
		limitador:  &limitador{},
	}
	c.anexo = clienteAnexoSeguro(c)
	for _, o := range opcoes {
		o(c)
	}
	return c
}

func dormirDeVerdade(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return fmt.Errorf("clickup: espera do limite: %w", ctx.Err())
	case <-t.C:
		return nil
	}
}
