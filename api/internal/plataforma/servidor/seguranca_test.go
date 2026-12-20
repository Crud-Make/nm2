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
// Aqui, os ataques que não precisam de banco; 403, 429 e sessão vencida estão em seguranca_sessao_test.go.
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

// semRecursoNoCaminho são rotas cujo parâmetro é um catálogo fixo, não recurso de tenant: não há "recurso do B".
var semRecursoNoCaminho = map[string]string{
	"/v1/listas/{tipo}":                   "tipo é enum do contrato; as opções são lidas e gravadas pelo tenant da sessão",
	"/v1/listas/{tipo}/ordem":             "tipo é enum do contrato; ids de outro tenant no corpo são ignorados (listas.Ordenar)",
	"/v1/painel/bom-dia/situacoes/{tipo}": "tipo é enum do contrato; os registros são lidos só do tenant da sessão",
	"/v1/conhecimento/tarefas/{tarefa}":   "id do ClickUp, não recurso do NM; os trechos são lidos só do tenant da sessão",
}

func TestSecurityGate(t *testing.T) {
	h := New(bancoFalso{}, "dev", rotasDosModulos(t, nil)...)
	for _, op := range lerContrato(t) {
		t.Run(op.Metodo+" "+op.Caminho, func(t *testing.T) {
			resp := atacar(t, h, op, nil)
			if op.Auth != "publico" && resp.Code != http.StatusUnauthorized {
				t.Errorf("sem credencial = %d, quero 401", resp.Code)
			}
			for _, sinal := range vazamentos {
				if strings.Contains(resp.Body.String(), sinal) {
					t.Errorf("a resposta vaza detalhe interno (%q)", sinal)
				}
			}
			if op.Limites != nil && op.Limites.CorpoMax != nil && *op.Limites.CorpoMax > 0 {
				grande := atacar(t, h, op, bytes.Repeat([]byte("a"), *op.Limites.CorpoMax+1))
				if grande.Code != http.StatusRequestEntityTooLarge {
					t.Errorf("corpo acima de x-limites = %d, quero 413", grande.Code)
				}
			}
			_, ok := fabricas[op.Caminho]
			if op.Tenant == "sessao" && parametroDeCaminho.MatchString(op.Caminho) && !ok && semRecursoNoCaminho[op.Caminho] == "" {
				t.Error("o gate ainda não testa tenant A pedindo recurso do B (404): registre a fábrica em seguranca_tenant_test.go")
			}
		})
	}
}
