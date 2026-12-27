package embedding

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func servidor(t *testing.T, status int, corpo string, visto func(*http.Request, []byte)) *OpenAI {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lido, _ := io.ReadAll(r.Body)
		if visto != nil {
			visto(r, lido)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, corpo)
	}))
	t.Cleanup(srv.Close)
	o := NovoOpenAI(&chaveFixa{chave: "chave-teste"}, srv.Client())
	o.url = srv.URL
	return o
}

func vetorJSON(dim int, valor float64) string {
	partes := make([]string, dim)
	for i := range partes {
		partes[i] = fmt.Sprint(valor)
	}
	return "[" + strings.Join(partes, ",") + "]"
}

func TestEmbedar_MontaPedidoELeNaOrdemDoIndice(t *testing.T) {
	corpo := `{"object":"list","model":"text-embedding-3-small","data":[` +
		`{"object":"embedding","index":1,"embedding":` + vetorJSON(Dimensoes, 0.2) + `},` +
		`{"object":"embedding","index":0,"embedding":` + vetorJSON(Dimensoes, 0.1) + `}],` +
		`"usage":{"prompt_tokens":7,"total_tokens":7}}`
	o := servidor(t, http.StatusOK, corpo, func(r *http.Request, lido []byte) {
		if r.URL.Path != "/v1/embeddings" || r.Header.Get("Authorization") != "Bearer chave-teste" {
			t.Errorf("requisição = %s %v", r.URL.Path, r.Header)
		}
		var p struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}
		if err := json.Unmarshal(lido, &p); err != nil || p.Model != Modelo || len(p.Input) != 2 {
			t.Errorf("corpo = %s (%v)", lido, err)
		}
	})
	r, err := o.Embedar(context.Background(), []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Tokens != 7 || r.Vetores[0][0] != 0.1 || r.Vetores[1][0] != 0.2 {
		t.Errorf("resultado = %d tokens, %v %v", r.Tokens, r.Vetores[0][0], r.Vetores[1][0])
	}
}

func TestEmbedar_DimensaoErradaRecusa(t *testing.T) {
	corpo := `{"data":[{"index":0,"embedding":` + vetorJSON(3, 0.1) + `}],"usage":{"total_tokens":1}}`
	if _, err := servidor(t, http.StatusOK, corpo, nil).Embedar(context.Background(), []string{"a"}); err == nil {
		t.Fatal("vetor de 3 dimensões passou")
	}
}

func TestEmbedar_ErrosPorStatus(t *testing.T) {
	casos := []struct {
		status int
		quero  error
	}{
		{http.StatusUnauthorized, ErrSemChave},
		{http.StatusTooManyRequests, ErrIndisponivel},
		{http.StatusBadGateway, ErrIndisponivel},
	}
	for _, c := range casos {
		corpo := `{"error":{"message":"Incorrect API key provided: sk-segredo","type":"invalid_request_error","code":"invalid_api_key"}}`
		_, err := servidor(t, c.status, corpo, nil).Embedar(context.Background(), []string{"a"})
		if !errors.Is(err, c.quero) {
			t.Errorf("status %d: erro = %v, quero %v", c.status, err, c.quero)
		}
		if err != nil && strings.Contains(err.Error(), "sk-segredo") {
			t.Errorf("status %d: a mensagem do provedor (com pedaço da chave) vazou no erro", c.status)
		}
	}
}

// Conta sem crédito ou no teto de gasto não é falha passageira: vira sem chave, para o job esperar de hora em hora em vez
// de esgotar, e a Central recebe 402 (spec 025, cenário 11). O 429 de ritmo segue passageiro.
func TestEmbedar_SemCreditoViraSemChave(t *testing.T) {
	casos := []struct {
		tipo, codigo string
		quero        error
		avisado      int
	}{
		{"insufficient_quota", "credit_balance_exhausted", ErrSemChave, http.StatusPaymentRequired},
		{"x", "insufficient_quota", ErrSemChave, http.StatusPaymentRequired},
		{"x", "project_spend_limit_exceeded", ErrSemChave, http.StatusPaymentRequired},
		{"x", "organization_usage_limit_exceeded", ErrSemChave, http.StatusPaymentRequired},
		{"requests", "rate_limit_exceeded", ErrIndisponivel, http.StatusTooManyRequests},
	}
	for _, c := range casos {
		corpo := fmt.Sprintf(`{"error":{"message":"conta de chave-teste","type":%q,"code":%q}}`, c.tipo, c.codigo)
		o := servidor(t, http.StatusTooManyRequests, corpo, nil)
		_, err := o.Embedar(context.Background(), []string{"a", "b"}) // dois textos: sem o pedido em dobro, um aviso só
		if !errors.Is(err, c.quero) || strings.Contains(err.Error(), "chave-teste") {
			t.Errorf("%s: erro = %v, quero %v sem a mensagem do provedor", c.codigo, err, c.quero)
		}
		if got := o.chave.(*chaveFixa); got.status != c.avisado || got.avisos != 1 {
			t.Errorf("%s: chaveiro recebeu %d em %d avisos, quero %d em um só", c.codigo, got.status, got.avisos, c.avisado)
		}
	}
}

func TestEmbedar_SemChaveNaoVaiARede(t *testing.T) {
	o := NovoOpenAI(&chaveFixa{chave: ""}, &http.Client{Transport: roundTripperFalha{t}})
	if _, err := o.Embedar(context.Background(), []string{"a"}); !errors.Is(err, ErrSemChave) {
		t.Fatalf("erro = %v, quero ErrSemChave", err)
	}
}

type roundTripperFalha struct{ t *testing.T }

func (r roundTripperFalha) RoundTrip(*http.Request) (*http.Response, error) {
	r.t.Error("foi à rede sem chave")
	return nil, errors.New("sem rede")
}

type chaveFixa struct {
	chave  string
	status int
	avisos int
}

func (c *chaveFixa) Chave(context.Context) string { return c.chave }
func (c *chaveFixa) Resultado(status int)         { c.status = status; c.avisos++ }

func TestEmbedar_PerguntaLentaPedeDeNovoEFicaComAPrimeira(t *testing.T) {
	antes := PrazoSegundoPedido
	PrazoSegundoPedido = 20 * time.Millisecond
	t.Cleanup(func() { PrazoSegundoPedido = antes })
	var pedidos atomic.Int32
	solta := make(chan struct{})
	corpo := `{"data":[{"index":0,"embedding":` + vetorJSON(Dimensoes, 0.1) + `}],"usage":{"total_tokens":1}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if pedidos.Add(1) == 1 {
			<-solta // o primeiro trava até o fim do teste
			return
		}
		_, _ = io.WriteString(w, corpo)
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(solta) })
	o := NovoOpenAI(&chaveFixa{chave: "chave-teste"}, srv.Client())
	o.url = srv.URL
	inicio := time.Now()
	if _, err := o.Embedar(context.Background(), []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(inicio); d > time.Second || pedidos.Load() != 2 {
		t.Errorf("levou %v com %d pedidos; quero o segundo pedido respondendo logo", d, pedidos.Load())
	}
}
