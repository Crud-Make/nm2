package ia

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// emOrdem responde a cada chamada com o próximo handler (o último se repete) e conta as chamadas.
func emOrdem(t *testing.T, hs ...http.HandlerFunc) (*OpenAI, *atomic.Int32) {
	t.Helper()
	chamadas := new(atomic.Int32)
	return comHandler(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body) // corpo lido, o servidor percebe o cliente que desiste
		n := int(chamadas.Add(1))
		hs[min(n, len(hs))-1](w, r)
	}), chamadas
}

func responde(status int, corpo string, cabecalho ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		for i := 0; i < len(cabecalho); i += 2 {
			w.Header().Set(cabecalho[i], cabecalho[i+1])
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, corpo)
	}
}

func mudo(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }

func TestConversar_FalhaPassageiraRepeteUmaVez(t *testing.T) {
	falhas := map[string]http.HandlerFunc{
		"504":                  responde(http.StatusGatewayTimeout, "<html>"),
		"conexão caída":        func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) },
		"corpo pela metade":    responde(http.StatusOK, "{", "Content-Length", "100"),
		"failed server_error":  responde(http.StatusOK, `{"status":"failed","error":{"code":"server_error","message":"m"},"output":[]}`),
		"429 que diz a espera": responde(http.StatusTooManyRequests, `{"error":{"code":"slow_down"}}`, "Retry-After-Ms", "1"),
	}
	for nome, falha := range falhas {
		o, chamadas := emOrdem(t, falha, responde(http.StatusOK, respostaOla))
		r, err := o.Conversar(t.Context(), pedidoSimples())
		if err != nil || r.Texto != "Olá, mundo" || r.Uso.Entrada != 10 || chamadas.Load() != 2 {
			t.Errorf("%s: resposta = %+v, erro = %v, chamadas = %d; quero a da segunda, com o uso só dela", nome, r, err, chamadas.Load())
		}
		if got := o.chave.(*chaveFixa); got.status != http.StatusOK {
			t.Errorf("%s: chaveiro recebeu %d por último, quero 200", nome, got.status)
		}
	}
}

func TestConversar_DuasFalhasDevolvemOMesmoErro(t *testing.T) {
	o, chamadas := emOrdem(t, responde(http.StatusGatewayTimeout, "<html>"))
	_, err := o.Conversar(t.Context(), pedidoSimples())
	quero := erroDoStatus(http.StatusGatewayTimeout, erroAPI{}).Error()
	if !errors.Is(err, ErrIndisponivel) || err.Error() != quero || chamadas.Load() != 2 {
		t.Errorf("erro = %v, chamadas = %d; quero %q em duas", err, chamadas.Load(), quero)
	}
	if got := o.chave.(*chaveFixa); got.status != http.StatusGatewayTimeout || got.avisos != 2 {
		t.Errorf("chaveiro recebeu %d em %d avisos, quero 504 nos dois", got.status, got.avisos)
	}
}

func TestConversar_NaoRepete(t *testing.T) {
	casos := map[string]http.HandlerFunc{
		"chave recusada":      responde(http.StatusUnauthorized, `{"error":{"code":"invalid_api_key"}}`),
		"sem crédito":         responde(http.StatusTooManyRequests, `{"error":{"code":"insufficient_quota"}}`, "Retry-After", "0"),
		"429 sem espera":      responde(http.StatusTooManyRequests, `{"error":{"code":"slow_down"}}`),
		"espera longa demais": responde(http.StatusServiceUnavailable, "", "Retry-After", "60"),
		"provedor manda não":  responde(http.StatusServiceUnavailable, "", "X-Should-Retry", "false"),
		"pedido inválido":     responde(http.StatusBadRequest, `{"error":{"type":"invalid_request_error"}}`),
		"recusa do modelo":    responde(http.StatusOK, `{"status":"incomplete","incomplete_details":{"reason":"content_filter"},"output":[]}`),
		"prazo da chamada":    mudo,
	}
	for nome, h := range casos {
		o, chamadas := emOrdem(t, h)
		if nome == "prazo da chamada" {
			o.cliente.Timeout = 100 * time.Millisecond // no lugar do PrazoChamada: vence sem o ctx de quem chama vencer
		}
		if _, err := o.Conversar(t.Context(), pedidoSimples()); err == nil || chamadas.Load() != 1 {
			t.Errorf("%s: erro = %v, chamadas = %d; quero erro numa chamada só", nome, err, chamadas.Load())
		}
	}
}

func TestConversar_NaoRepeteSemCtx(t *testing.T) {
	ctx, cancelar := context.WithCancel(t.Context())
	o, chamadas := emOrdem(t, func(_ http.ResponseWriter, r *http.Request) { cancelar(); <-r.Context().Done() })
	if _, err := o.Conversar(ctx, pedidoSimples()); !errors.Is(err, context.Canceled) || chamadas.Load() != 1 {
		t.Errorf("cancelado: erro = %v, chamadas = %d; quero Canceled numa só", err, chamadas.Load())
	}

	curto, fim := context.WithTimeout(t.Context(), 5*time.Second)
	defer fim()
	o, chamadas = emOrdem(t, responde(http.StatusGatewayTimeout, ""))
	o.espera = 9 * time.Second
	if _, err := o.Conversar(curto, pedidoSimples()); !errors.Is(err, ErrIndisponivel) || curto.Err() != nil || chamadas.Load() != 1 {
		t.Errorf("não cabe: erro = %v, ctx = %v, chamadas = %d; quero o 504 na hora", err, curto.Err(), chamadas.Load())
	}
}
