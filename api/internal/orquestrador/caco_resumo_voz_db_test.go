package orquestrador

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Do fim da ligação ao resumo na conversa: a rota publica o evento (o barramento recusava "falas" e nenhum resumo saía)
// e o assinante lê dele quantas falas resumir. Ligação enorme não estoura a contagem do evento.
func TestVozEncerradaViraResumoNaConversa(t *testing.T) {
	a := novoInterno(t, iateste.Texto(`{"resumo":"**Assuntos**\n- prazo do recurso","pendencias":[]}`))
	e := a.equipe(t)
	eu := quem(e.tenant, e.usuario)
	falas := []chat.FalaAoVivo{{Papel: "usuario", Texto: "e o recurso?"}, {Papel: "caco", Texto: "vence sexta"}, {Papel: "usuario", Texto: "certo"}}
	if err := chat.GravarFalas(t.Context(), a.pool, chat.Nomes(a.n.pessoas.Donos.Nomes), eu, falas); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequestWithContext(sessao.ComIdentidade(t.Context(), eu), http.MethodPost,
		"/v1/caco/voz/encerrada", strings.NewReader(`{"sessao":"019a0000-0000-7000-8000-000000000001","falas":1500}`))
	w := httptest.NewRecorder()
	a.memoria().vozEncerradaHTTP(w, r)
	if w.Code != http.StatusAccepted {
		t.Fatalf("encerrar a voz = %d %s, quer 202", w.Code, w.Body)
	}
	var dados eventos.Dados
	a.scan(t, `SELECT dados FROM eventos WHERE tenant_id = $1 AND nome = $2`, &dados, e.tenant, EventoVozEncerrada)
	if err := a.memoria().ResumirVoz(t.Context(), eventos.Recebido{TenantID: e.tenant, Nome: EventoVozEncerrada, Dados: dados}); err != nil {
		t.Fatal(err)
	}
	e.conversa = dados.ID("conversaId")
	if rs := a.respostas(t, e); len(rs) != 2 || !strings.Contains(rs[1], "Resumo da ligação") || !strings.Contains(rs[1], "prazo do recurso") {
		t.Fatalf("mensagens do Caco = %q, quer a fala e o resumo da ligação", rs)
	}
}
