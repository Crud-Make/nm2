package bi

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

// Valor e medição da spec 039: bi_semana_aberta e bi_leitura_pedida saem no log, sem dado pessoal.
func TestEventosDeMedicao(t *testing.T) {
	var log bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })

	m := novaMesa(t)
	m.modelo.texto = leituraBoa
	c := m.conversa(t, "a", "Joana Pereira", "2026-10-27 09:00")
	m.mensagem(t, "a", c, "cliente", "2026-10-27 09:00")
	m.pedir(t, "a", http.MethodGet, "/v1/bi/semana?inicio=2026-10-26", "", nil)
	m.pedir(t, "a", http.MethodPost, "/v1/bi/semana/leitura", `{"inicio":"2026-10-26"}`, nil)

	saida := log.String()
	tenant := "tenant_id=" + m.tenant["a"].String()
	for _, quero := range []string{"msg=bi_semana_aberta " + tenant + " semana=2026-10-26", "msg=bi_leitura_pedida " + tenant + " resultado=ok"} {
		if !strings.Contains(saida, quero) {
			t.Errorf("log sem %q:\n%s", quero, saida)
		}
	}
	if strings.Contains(saida, "Joana") {
		t.Errorf("log com dado pessoal:\n%s", saida)
	}
}
