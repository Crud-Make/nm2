package orquestrador

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// respostaDoCaco grava uma resposta do agente na conversa da equipe e o pedido dela, com ou sem ferramenta.
func (a ambienteInterno) respostaDoCaco(t *testing.T, e equipeInterna, ferramentas []string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	a.scan(t, `INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id, ferramentas, resultado)
		VALUES ($1, $2, $3, $4, $5, 'respondeu') RETURNING id`, new(pgtype.UUID), e.tenant, e.usuario, e.conversa, e.mensagem, ferramentas)
	a.scan(t, `INSERT INTO chat_mensagens (tenant_id, conversa_id, texto, do_agente, criada_em)
		VALUES ($1, $2, 'Você recebeu R$ 10', true, now() + interval '1 second') RETURNING id`, &id, e.tenant, e.conversa)
	return id
}

// avaliacao monta a Avaliacao do ambiente; ensinar vê o que iria à base, nil = sem a base.
func (a ambiente) avaliacao(ensinar func(sessao.Identidade, conhecimento.Sugestao)) *Avaliacao {
	if ensinar == nil {
		return NovaAvaliacao(a.pool, nil)
	}
	return NovaAvaliacao(a.pool, func(_ context.Context, _ pgx.Tx, quem sessao.Identidade, g conhecimento.Sugestao) (bool, func(), error) {
		ensinar(quem, g)
		return g.Resposta != "", nil, nil
	})
}

// anotaNaBase conta as respostas que a direção põe no ar.
func anotaNaBase(anotadas *int) func(sessao.Identidade, conhecimento.Sugestao) {
	return func(quem sessao.Identidade, g conhecimento.Sugestao) {
		if quem.Papel == sessao.Admin && g.Resposta != "" {
			*anotadas++
		}
	}
}

func avaliar(t *testing.T, a *Avaliacao, e equipeInterna, usuario, msg pgtype.UUID, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(sessao.ComIdentidade(t.Context(), quem(e.tenant, usuario)),
		http.MethodPut, "/v1/caco/mensagens/"+msg.String()+"/avaliacao", strings.NewReader(corpo))
	r.SetPathValue("id", msg.String())
	w := httptest.NewRecorder()
	a.avaliarHTTP(w, r)
	return w
}

func TestAvaliacao_NegativaComMotivoViraCorrecaoEReavaliarTroca(t *testing.T) {
	a := novoInterno(t)
	e := a.equipe(t)
	msg := a.respostaDoCaco(t, e, []string{"financeiro_resumo"})

	if w := avaliar(t, a.avaliacao(nil), e, e.usuario, msg, `{"nota":-1,"motivo":"o valor era R$ 20"}`); w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	ms, err := memoriasDoContexto(t.Context(), a.pool, quem(e.tenant, e.usuario), pgtype.UUID{}, "", memoriasNoContexto)
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 1 || ms[0].Tipo != "correcao" || !strings.Contains(ms[0].Texto, "o valor era R$ 20") ||
		!strings.Contains(ms[0].Texto, "quanto recebi?") {
		t.Fatalf("memórias = %+v", ms)
	}
	if b := blocoDeMemorias(ms); !strings.Contains(b, "[correcao, pessoa, ") {
		t.Fatalf("correção fora do prompt: %q", b)
	}

	if w := avaliar(t, a.avaliacao(nil), e, e.usuario, msg, `{"nota":1}`); w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	ms, _ = memoriasDoContexto(t.Context(), a.pool, quem(e.tenant, e.usuario), pgtype.UUID{}, "", memoriasNoContexto)
	if len(ms) != 1 || ms[0].Tipo != "acerto" {
		t.Fatalf("depois do 👍 com ferramenta: %+v", ms)
	}
	if n := a.contar(t, `SELECT count(*) FROM caco_avaliacoes WHERE tenant_id = $1`, e.tenant); n != 1 {
		t.Fatalf("avaliações = %d, quer 1 (única por mensagem e pessoa)", n)
	}
}

func TestAvaliacao_PositivaSemFerramentaNaoLembra(t *testing.T) {
	a := novoInterno(t)
	e := a.equipe(t)
	msg := a.respostaDoCaco(t, e, []string{})
	if w := avaliar(t, a.avaliacao(nil), e, e.usuario, msg, `{"nota":1}`); w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	if n := a.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1`, e.tenant); n != 0 {
		t.Fatalf("memórias = %d, quer 0", n)
	}
	if w := avaliar(t, a.avaliacao(nil), e, e.usuario, msg, `{"nota":2}`); w.Code != http.StatusBadRequest {
		t.Fatalf("nota 2: status %d, quer 400", w.Code)
	}
}

func TestAvaliacao_OutroTenantEQuemNaoParticipaDao404(t *testing.T) {
	a := novoInterno(t)
	e := a.equipe(t)
	msg := a.respostaDoCaco(t, e, []string{})
	outra := a.equipe(t)
	if w := avaliar(t, a.avaliacao(nil), outra, outra.usuario, msg, `{"nota":-1,"motivo":"x"}`); w.Code != http.StatusNotFound {
		t.Fatalf("outro tenant: status %d, quer 404", w.Code)
	}
	if w := avaliar(t, a.avaliacao(nil), e, e.outro, msg, `{"nota":-1,"motivo":"x"}`); w.Code != http.StatusNotFound {
		t.Fatalf("não participante: status %d, quer 404", w.Code)
	}
	if n := a.contar(t, `SELECT count(*) FROM caco_avaliacoes WHERE tenant_id = $1`, e.tenant); n != 0 {
		t.Fatalf("gravou %d avaliações de fora", n)
	}
}

func TestAvaliacao_SemSessaoDa401(t *testing.T) {
	a := novoInterno(t)
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/v1/caco/mensagens/x/avaliacao", strings.NewReader(`{"nota":1}`))
	w := httptest.NewRecorder()
	a.avaliacao(nil).RotasAvaliacao(nil)[0].Handler(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, quer 401", w.Code)
	}
}

func TestAvaliacao_RespostaCertaDaDirecaoVaiParaBaseEDoAtendenteNao(t *testing.T) {
	a := novoInterno(t)
	e := a.equipe(t)
	var anotados []string
	av := a.avaliacao(func(quem sessao.Identidade, g conhecimento.Sugestao) {
		if quem.Papel == sessao.Admin {
			anotados = append(anotados, g.Pergunta+"→"+g.Resposta)
		}
	})
	msg := a.respostaDoCaco(t, e, []string{})
	corpo := `{"nota":-1,"respostaCerta":"Você recebeu R$ 20"}`

	if w := avaliar(t, av, e, e.usuario, msg, corpo); w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	if len(anotados) != 0 {
		t.Fatalf("atendente mexeu na base: %v", anotados)
	}
	ms, _ := memoriasDoContexto(t.Context(), a.pool, quem(e.tenant, e.usuario), pgtype.UUID{}, "", memoriasNoContexto)
	if len(ms) != 1 || ms[0].DoEscritorio || !strings.Contains(ms[0].Texto, "R$ 20") {
		t.Fatalf("memória pessoal = %+v", ms)
	}

	r := httptest.NewRequestWithContext(sessao.ComIdentidade(t.Context(), sessao.Identidade{TenantID: e.tenant,
		UsuarioID: e.usuario, Papel: sessao.Admin}), http.MethodPut, "/", strings.NewReader(corpo))
	r.SetPathValue("id", msg.String())
	w := httptest.NewRecorder()
	av.avaliarHTTP(w, r)
	if w.Code != http.StatusOK || len(anotados) != 1 || !strings.Contains(anotados[0], "quanto recebi?→Você recebeu R$ 20") {
		t.Fatalf("status %d, anotados %v", w.Code, anotados)
	}
	ms, _ = memoriasDoContexto(t.Context(), a.pool, quem(e.tenant, e.usuario), pgtype.UUID{}, "", memoriasNoContexto)
	if len(ms) != 1 || !ms[0].DoEscritorio {
		t.Fatalf("memória do escritório = %+v", ms)
	}
}
