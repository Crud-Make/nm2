package orquestrador

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 063, itens 6 e 7, contra o Postgres: a ação proposta só roda no aceite, uma vez, com quem aceitou.

// executorFalso é um agente de domínio que propõe a ação e conta as execuções.
type executorFalso struct {
	agenteFalso
	mu        sync.Mutex
	execucoes []equipe.Acao
	erroExec  error
}

func (f *executorFalso) ExecutarAcao(_ context.Context, _ sessao.Identidade, a equipe.Acao) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.erroExec != nil {
		return "", f.erroExec
	}
	f.execucoes = append(f.execucoes, a)
	return "Marquei a reunião.", nil
}

func (f *executorFalso) executou() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.execucoes) }

type negadaFalsa struct{}

func (negadaFalsa) Error() string    { return "papel sem a ferramenta marcar_reuniao" }
func (negadaFalsa) AcaoNegada() bool { return true }

// propostaDeAcao faz o agente da agenda propor uma ação e devolve o id do cartão.
func (a ambienteInterno) propostaDeAcao(t *testing.T, e equipeInterna) (*executorFalso, pgtype.UUID) {
	t.Helper()
	ex := &executorFalso{}
	ex.resposta = equipe.Resposta{Acao: &equipe.Acao{Tipo: "agenda.marcar_reuniao", Resumo: "Reunião amanhã às 10h",
		Dados: []byte(`{"inicio":"2026-12-03T10:00:00-03:00"}`)}}
	a.n.agentes.Agenda = ex
	a.perguntar(t, e)
	return ex, a.propostaDaConversa(t, e)
}

func TestInterno_AcaoPropostaSoRodaNoAceite(t *testing.T) {
	a := novoInterno(t, classificou("agenda", 0.9))
	e := a.equipe(t)
	ex, id := a.propostaDeAcao(t, e)
	if got := a.respostas(t, e); !slices.Equal(got, []string{textoAcao}) || ex.executou() != 0 {
		t.Fatalf("respostas = %q, execuções = %d", got, ex.executou())
	}
	p, err := a.cartoes().VerProposta(t.Context(), quem(e.tenant, e.usuario), id)
	if err != nil || p.Tipo != "agenda.marcar_reuniao" || p.Resumo != "Reunião amanhã às 10h" || p.Rascunho != (RascunhoDaProposta{}) {
		t.Fatalf("proposta = %+v, %v", p, err)
	}
	um, err := a.cartoes().AceitarProposta(t.Context(), quem(e.tenant, e.usuario), id, Complemento{})
	if err != nil || um.Texto != "Marquei a reunião." || um.Tarefa != nil || um.Proposta.Status != internaAceita {
		t.Fatalf("aceite = %+v, %v", um, err)
	}
	if _, err := a.cartoes().AceitarProposta(t.Context(), quem(e.tenant, e.usuario), id, Complemento{}); err != nil || ex.executou() != 1 {
		t.Fatalf("repetir = %v, execuções = %d", err, ex.executou())
	}
	if string(ex.execucoes[0].Dados) == "" || ex.execucoes[0].Tipo != "agenda.marcar_reuniao" {
		t.Fatalf("ação executada = %+v", ex.execucoes[0])
	}
}

func TestInterno_AcaoQueFalhaSegueAberta(t *testing.T) {
	a := novoInterno(t, classificou("agenda", 0.9))
	e := a.equipe(t)
	ex, id := a.propostaDeAcao(t, e)
	ex.erroExec = negadaFalsa{}
	if _, err := a.cartoes().AceitarProposta(t.Context(), quem(e.tenant, e.usuario), id, Complemento{}); !negada(err) {
		t.Fatalf("negada = %v", err)
	}
	if a.status(t, e, id) != internaAberta {
		t.Fatal("ação que falhou fechou a proposta")
	}
	if _, err := a.cartoes().RecusarProposta(t.Context(), quem(e.tenant, e.usuario), id); err != nil || ex.executou() != 0 {
		t.Fatalf("recusar = %v, execuções = %d", err, ex.executou())
	}
}

func TestInterno_ConfirmaPelaFalaExecutaAcao(t *testing.T) {
	a := novoInterno(t, classificou("agenda", 0.9))
	e := a.equipe(t)
	ex, id := a.propostaDeAcao(t, e)
	a.falar(t, &e, "Confirma")
	if got := a.respostas(t, e); got[len(got)-1] != "Marquei a reunião." || ex.executou() != 1 || a.status(t, e, id) != internaAceita {
		t.Fatalf("confirma = %q, execuções = %d", got, ex.executou())
	}
}

func TestInterno_DominioSemAgenteForaDoEscopo(t *testing.T) {
	a := novoInterno(t, classificou("comercial", 0.9))
	e := a.equipe(t)
	a.perguntar(t, e)
	if dominio, resultado := a.pedido(t, e); dominio.String != dominioNenhum || resultado.String != resultadoForaDoEscopo {
		t.Fatalf("pedido = %v, %v", dominio, resultado)
	}
}

func TestInterno_AcaoDeOutroNaoEncontrada(t *testing.T) {
	a := novoInterno(t, classificou("agenda", 0.9))
	e := a.equipe(t)
	ex, id := a.propostaDeAcao(t, e)
	if _, err := a.cartoes().AceitarProposta(t.Context(), quem(e.tenant, e.outro), id, Complemento{}); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("outro usuário = %v", err)
	}
	if _, err := a.cartoes().AceitarProposta(t.Context(), quem(pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, e.usuario), id, Complemento{}); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("outro tenant = %v", err)
	}
	if ex.executou() != 0 {
		t.Fatal("executou a ação de outro")
	}
}
