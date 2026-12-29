package orquestrador

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// A recusa de regra da tarefa (descrição com NUL) no aceite vira 422 com a mensagem da regra, sem log de erro.
func TestInterno_AceitarComRegraRecusadaDa422SemLog(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	id := a.proposta(t, e)
	var logs bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })

	corpo := `{"descricao":"Ligar\u0000perito","responsavelId":"` + e.outro.String() + `"}`
	r := httptest.NewRequestWithContext(sessao.ComIdentidade(t.Context(), quem(e.tenant, e.usuario)),
		http.MethodPost, "/v1/agente-interno/propostas/"+id.String()+"/aceitar", strings.NewReader(corpo))
	r.SetPathValue("id", id.String())
	w := httptest.NewRecorder()
	a.cartoes().aceitarHTTP(w, r)

	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `"title"`) {
		t.Fatalf("status %d, corpo %s; quer 422 com o título da regra", w.Code, w.Body.String())
	}
	if strings.Contains(logs.String(), "level=ERROR") {
		t.Fatalf("logou erro: %s", logs.String())
	}
	if n := a.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1`, e.tenant); n != 0 {
		t.Fatalf("criou %d tarefas com a regra recusada", n)
	}
}
