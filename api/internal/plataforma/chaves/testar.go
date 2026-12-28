package chaves

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// prazoTeste é o teto do teste inteiro da chave no provedor: na openai são duas chamadas, e uma delas gera texto.
const prazoTeste = 20 * time.Second

// recusa é a chave nova que não serve: 422 com este texto, nada gravado, e a anterior segue valendo (cenários 3, 12 e 14).
type recusa string

func (r recusa) Error() string { return "chaves: " + string(r) }

const (
	errRecusada   = recusa("o provedor recusou a chave")
	errSemCredito = recusa("a conta do provedor está sem crédito")
	errBloqueada  = recusa("o provedor bloqueou o acesso deste servidor ou projeto")
)

// ErrIndisponivel é rede, timeout ou resposta inesperada no teste: 503, nada gravado (cenário 4).
var ErrIndisponivel = errors.New("chaves: não deu para testar agora")

// falhaTeste junta à causa o detalhe que a tela mostra, para achar o motivo sem o log do servidor (cenário 15).
type falhaTeste struct {
	causa   error
	detalhe string // só texto nosso e códigos filtrados: vai sem escape no title
}

func (f falhaTeste) Error() string { return f.causa.Error() + f.detalhe }
func (f falhaTeste) Unwrap() error { return f.causa }

// testador confere a chave no provedor antes de gravar; o teste troca por um httptest.
type testador interface {
	Testar(ctx context.Context, p Provedor, chave string) error
}

// provedorHTTP faz na OpenAI só as chamadas que o sistema usa: pedir outra (GET /v1/models) recusava chave restrita válida.
type provedorHTTP struct {
	cliente *http.Client
	base    string
}

func novoProvedorHTTP(cliente *http.Client) provedorHTTP {
	return provedorHTTP{cliente: cliente, base: "https://api.openai.com"}
}

// chamada é o pedido mínimo a uma função do provedor; funcao completa o texto de quem não tem permissão para ela.
type chamada struct{ caminho, etapa, modelo, funcao, corpo string }

// falha descreve onde o teste parou: " [etapa Embeddings, modelo x, HTTP 401, código y]".
func (c chamada) falha(causa error, resposta string) error {
	return falhaTeste{causa, " [etapa " + c.etapa + ", modelo " + c.modelo + ", " + resposta + "]"}
}

var (
	chamadaEmbeddings = chamada{
		caminho: "/v1/embeddings", etapa: "Embeddings", modelo: embedding.Modelo, funcao: "a base de conhecimento (Embeddings)",
		corpo: `{"model":"` + embedding.Modelo + `","input":"ok"}`,
	}
	// 16 é o menor max_output_tokens que a API aceita.
	chamadaResponses = chamada{
		caminho: "/v1/responses", etapa: "Responses", modelo: ia.ModeloConversa, funcao: "conversar (Responses)",
		corpo: `{"model":"` + ia.ModeloConversa + `","input":"ok","max_output_tokens":16,"store":false}`,
	}
)

// Testar usa a chave no que o sistema vai usar: a da OpenAI gera embedding e resposta; a do MinutoNM, só resposta.
func (t provedorHTTP) Testar(ctx context.Context, p Provedor, chave string) error {
	if p == GoogleClientID || p == GoogleClientSecret {
		return nil // o par só se confere no consentimento do Google: não há chamada que teste um dos dois sozinho
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoTeste)
	defer cancelar()
	if p == OpenAI {
		if err := t.chamar(ctx, p, chamadaEmbeddings, chave); err != nil {
			return err
		}
	}
	return t.chamar(ctx, p, chamadaResponses, chave)
}

// chamar nunca põe no erro nem no log a chave ou a mensagem do provedor (que pode repeti-la): só o status e o código.
func (t provedorHTTP) chamar(ctx context.Context, p Provedor, c chamada, chave string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.base+c.caminho, strings.NewReader(c.corpo))
	if err != nil {
		return fmt.Errorf("chaves: montar teste: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+chave)
	resp, err := t.cliente.Do(req)
	if err != nil {
		resposta := "sem resposta HTTP"
		if errors.Is(err, context.DeadlineExceeded) {
			resposta += " no prazo"
		}
		return c.falha(fmt.Errorf("%w: %w", ErrIndisponivel, err), resposta)
	}
	defer func() { _ = resp.Body.Close() }()                // só o status e o código do erro importam
	lido, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16)) // corpo cortado: o status basta
	e := lerErro(lido)
	if resp.StatusCode == http.StatusOK && e.situacao != "failed" {
		return nil
	}
	err = classificar(resp.StatusCode, e, c)
	var r recusa
	if errors.As(err, &r) {
		slog.WarnContext(ctx, "chaves: provedor recusou a chave nova",
			"motivo", string(r), "provedor", p, "caminho", c.caminho, "status", resp.StatusCode, "codigo", e.codigoSeguro())
	}
	return c.falha(err, fmt.Sprintf("HTTP %d, %s", resp.StatusCode, e.rotulo()))
}

func classificar(status int, e erroProvedor, c chamada) error {
	negado := status == http.StatusUnauthorized || status == http.StatusForbidden
	switch {
	case ia.SemCredito(e.Type, e.Code):
		return errSemCredito
	case negado && e.semPermissao():
		return recusa("a chave não tem permissão para " + c.funcao)
	case e.Code == "model_not_found" && (status == http.StatusForbidden || status == http.StatusNotFound):
		return recusa("o projeto da chave não tem acesso ao modelo " + c.modelo)
	case status == http.StatusForbidden, negado && e.Code == "ip_not_authorized":
		return errBloqueada
	case negado:
		return errRecusada
	default:
		return fmt.Errorf("%w: %s status %d %s", ErrIndisponivel, c.caminho, status, e.codigoSeguro())
	}
}
