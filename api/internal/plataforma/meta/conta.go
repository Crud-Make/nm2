package meta

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Situacao é o canal da Meta (WhatsApp ou Instagram) como a tela de Conexões o mostra; tempo zero = sem o dado.
type Situacao struct {
	Existe    bool // há canal cadastrado para o escritório
	Conta     string
	TemToken  bool
	GravadoEm time.Time
	CaiuEm    time.Time
	UltimaEm  time.Time // preenchido por quem junta as peças (a última mensagem é do módulo conversa)
}

// Falhas da conferência de token; o handler traduz em 422 e 503 sem gravar nada.
var (
	ErrTokenRecusado   = errors.New("a Meta recusou o token")
	ErrTokenOutraConta = errors.New("o token é de outra conta")
	ErrMetaFora        = errors.New("graph api da Meta fora do ar")
)

// IDDaConta pergunta à Meta de quem é o token (GET url, Bearer) e devolve o campo pedido da resposta.
// 4xx = token recusado; rede, 5xx e 429 = Meta fora. O token nunca entra na URL, no erro nem no log.
func IDDaConta(ctx context.Context, cliente *http.Client, url, token, campo string) (string, error) {
	ctx, cancelar := context.WithTimeout(ctx, PrazoEnvio)
	defer cancelar()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("montar conferência do token: %w", err)
	}
	Bearer(req, token)
	var resp map[string]any
	if err := Chamar(cliente, req, &resp); err != nil {
		if recusa, ok := errors.AsType[*ErroEnvio](err); ok {
			if recusa.Status >= http.StatusInternalServerError || recusa.Status == http.StatusTooManyRequests {
				return "", fmt.Errorf("%w: http %d", ErrMetaFora, recusa.Status)
			}
			return "", ErrTokenRecusado
		}
		return "", fmt.Errorf("%w: %w", ErrMetaFora, err)
	}
	id, _ := resp[campo].(string)
	if id == "" {
		return "", ErrTokenRecusado
	}
	return id, nil
}

// ConferirConta falha com ErrTokenOutraConta se o token não for da conta esperada.
func ConferirConta(ctx context.Context, cliente *http.Client, url, token, campo, esperada string) error {
	id, err := IDDaConta(ctx, cliente, url, token, campo)
	if err != nil {
		return err
	}
	if id != esperada {
		return ErrTokenOutraConta
	}
	return nil
}

// AcessoVencido diz se o envio caiu pelo erro 190 (token vencido ou revogado).
func AcessoVencido(err error) bool {
	recusa, ok := errors.AsType[*ErroEnvio](err)
	return ok && recusa.Codigo == CodigoAcessoVencido
}
