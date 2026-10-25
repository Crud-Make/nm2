package captacao

import (
	"net/http"
	"strings"
	"testing"
)

// Lead novo vira uma entrega de webhook (spec 017) só com campo público; o repetido não gera outra.
func TestLeadNovoAvisaWebhookSemDadoInterno(t *testing.T) {
	a := novoAmbiente(t)
	_, token := a.criarFonte(t, `{"nome":"Site"}`)
	var destino string
	err := a.pool.QueryRow(t.Context(), `INSERT INTO destinos_webhook (tenant_id, nome, url, eventos, segredo_cifrado)
		VALUES ($1, 'Planilha', 'https://example.com', '{lead.recebido}', '\x00') RETURNING id::text`, a.tenantA).Scan(&destino)
	if err != nil {
		t.Fatal(err)
	}
	corpo := []byte(`{"nome":"Maria","telefone":"11987654321","consentimento":true,"cidade":"SP"}`)
	for range 2 {
		if r := a.chamar(t, http.MethodPost, "/entrada/"+token, "", "application/json", corpo); r.Code != 200 {
			t.Fatalf("entrada = %d %s", r.Code, r.Body)
		}
	}
	var n int
	var enviado string
	err = a.pool.QueryRow(t.Context(), `SELECT count(*), max(corpo::text) FROM entregas_webhook
		WHERE destino_id = $1 AND evento = 'lead.recebido'`, destino).Scan(&n, &enviado)
	if err != nil || n != 1 {
		t.Fatalf("entregas = %d, %v; quero 1", n, err)
	}
	if !strings.Contains(enviado, `"nome": "Maria"`) {
		t.Errorf("corpo sem o nome: %s", enviado)
	}
	for _, proibido := range []string{"consentimento", "tenant", a.tenantA.String(), "SP"} {
		if strings.Contains(enviado, proibido) {
			t.Errorf("corpo leva %q: %s", proibido, enviado)
		}
	}
}
