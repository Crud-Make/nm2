package servidor

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// API Security Gate: ataques gerados a partir do inventário, para toda rota do contrato.
// O que o gate ainda não sabe testar reprova a rota, em vez de deixá-la passar sem prova.

var parametroDeCaminho = regexp.MustCompile(`\{[^}]+\}`)

// vazamentos são sinais de detalhe interno numa resposta de erro.
var vazamentos = []string{"goroutine ", "panic:", "SQLSTATE", ".go:", "pgx", "runtime/"}

func atacar(t *testing.T, h http.Handler, op operacao, corpo []byte) *httptest.ResponseRecorder {
	t.Helper()
	caminho := parametroDeCaminho.ReplaceAllString(op.Caminho, "x")
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, httptest.NewRequestWithContext(t.Context(), op.Metodo, caminho, bytes.NewReader(corpo)))
	return resp
}

func TestSecurityGate(t *testing.T) {
	h := Novo(bancoFalso{}, "dev", rotasDosModulos()...)
	for _, op := range lerContrato(t) {
		t.Run(op.Metodo+" "+op.Caminho, func(t *testing.T) {
			resp := atacar(t, h, op, nil)
			if op.Auth != "publico" && resp.Code != http.StatusUnauthorized {
				t.Errorf("sem credencial: esperava 401, veio %d", resp.Code)
			}
			for _, sinal := range vazamentos {
				if strings.Contains(resp.Body.String(), sinal) {
					t.Errorf("a resposta vaza detalhe interno (%q)", sinal)
				}
			}
			if op.Limites != nil && op.Limites.CorpoMax != nil && *op.Limites.CorpoMax > 0 {
				grande := atacar(t, h, op, bytes.Repeat([]byte("a"), *op.Limites.CorpoMax+1))
				if grande.Code != http.StatusRequestEntityTooLarge {
					t.Errorf("corpo acima de x-limites: esperava 413, veio %d", grande.Code)
				}
			}
			if op.Papel != "nenhum" {
				t.Error("o gate ainda não testa x-papel (403): escreva esse teste antes desta rota")
			}
			if op.Tenant == "sessao" {
				t.Error("o gate ainda não testa tenant A pedindo recurso do B (404): escreva antes desta rota")
			}
			if op.Limites != nil && op.Limites.RateLimit != "nenhum" {
				t.Error("o gate ainda não testa rate limit (429): escreva esse teste antes desta rota")
			}
		})
	}
}
