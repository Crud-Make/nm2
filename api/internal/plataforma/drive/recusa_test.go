package drive

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// O reason decide: recusa do arquivo, limite de uso, credencial ou falha passageira; a mensagem do Google não vaza no erro.
func TestBaixarClassificaARecusaDoGoogle(t *testing.T) {
	const recusa, limite, revogado, passageiro = "recusa", "limite", "revogado", "passageiro"
	casos := []struct {
		status int
		reason string
		quer   string
	}{
		{403, "cannotDownloadFile", recusa},
		{403, "cannotDownloadAbusiveFile", recusa},
		{403, "exportSizeLimitExceeded", recusa},
		{403, "fileNotExportable", recusa},
		{400, "badRequest", recusa},
		{403, "rateLimitExceeded", limite},
		{403, "userRateLimitExceeded", limite},
		{403, "dailyLimitExceeded", limite},
		{429, "rateLimitExceeded", limite},
		{429, "", limite},
		{401, "authError", revogado},
		{403, "downloadQuotaExceeded", passageiro}, // a cota do arquivo volta sozinha
		{403, "domainPolicy", passageiro},          // é da conta inteira
		{403, "", passageiro},
		{503, "backendError", passageiro},
	}
	for _, c := range casos {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(c.status)
			if c.reason != "" {
				_, _ = io.WriteString(w, `{"error":{"errors":[{"reason":"`+c.reason+`","message":"ana@x.com Contrato da Ana"}],"message":"ana@x.com"}}`)
			}
		}))
		_, err := (&Pasta{http: srv.Client(), api: srv.URL}).Baixar(t.Context(), Arquivo{ID: "x", Mime: "application/pdf"})
		srv.Close()
		got := passageiro
		if _, ok := errors.AsType[Recusa](err); ok {
			got = recusa
		} else if errors.Is(err, ErrLimite) {
			got = limite
		} else if errors.Is(err, ErrRevogado) {
			got = revogado
		}
		if err == nil || got != c.quer || strings.Contains(err.Error(), "ana@x.com") {
			t.Errorf("%d %s: %v (%s), quer %s", c.status, c.reason, err, got, c.quer)
		}
	}
}
