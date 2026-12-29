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
	durante   func() // roda no meio da ação, como a página que fecha
}

func (f *executorFalso) ExecutarAcao(ctx context.Context, _ sessao.Identidade, a equipe.Acao) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.durante != nil {
		f.durante()
	}
	if f.erroExec != nil {
		return "", f.erroExec
	}
	f.execucoes = append(f.execucoes, a)
	return "Marquei a reunião.", ctx.Err() // como o dono de verdade: cancelado no fim, dá erro mesmo tendo feito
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

// A pessoa fecha a página no meio da ação: ela termina, o aceite é gravado e confirmar de novo não repete.
func TestInterno_AcaoFeitaComPaginaFechadaNaoRepete(t *testing.T) {
	a := novoInterno(t, classificou("agenda", 0.9))
	e := a.equipe(t)
	ex, id := a.propostaDeAcao(t, e)
	ctx, fecharPagina := context.WithCancel(t.Context())
	ex.durante = fecharPagina
	_, primeiro := a.cartoes().AceitarProposta(ctx, quem(e.tenant, e.usuario), id, Complemento{})
	status := a.status(t, e, id)
	_, segundo := a.cartoes().AceitarProposta(t.Context(), quem(e.tenant, e.usuario), id, Complemento{})
	if ex.executou() != 1 || status != internaAceita || segundo != nil {
		t.Fatalf("execuções = %d, status = %q, primeiro = %v, segundo = %v", ex.executou(), status, primeiro, segundo)
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'agente_interno.proposta_aceita.v1'`, e.tenant); n != 1 {
		t.Fatalf("eventos de aceite = %d", n)
	}
}

// O servidor caiu com a ação começada: ninguém sabe se ela terminou, então confirmar não repete e recusar não vale.
func TestInterno_AcaoComecadaNaoRepeteNemRecusa(t *testing.T) {
	a := novoInterno(t, classificou("agenda", 0.9))
	e := a.equipe(t)
	ex, id := a.propostaDeAcao(t, e)
	if _, err := a.pool.Exec(t.Context(), `UPDATE propostas_agente_interno SET executando_em = now()
		WHERE tenant_id = $1 AND id = $2`, e.tenant, id); err != nil {
		t.Fatal(err)
	}
	_, err := a.cartoes().AceitarProposta(t.Context(), quem(e.tenant, e.usuario), id, Complemento{})
	if nf, ok := errors.AsType[*naoFeita](err); !ok || nf.motivo != textoJaComecou {
		t.Fatalf("aceitar = %v", err)
	}
	a.falar(t, &e, "Confirma")
	if got := a.respostas(t, e); got[len(got)-1] != textoJaComecou || ex.executou() != 0 {
		t.Fatalf("confirma = %q, execuções = %d", got, ex.executou())
	}
	if _, err := a.cartoes().RecusarProposta(t.Context(), quem(e.tenant, e.usuario), id); !errors.Is(err, ErrPropostaFechada) || a.status(t, e, id) != internaAberta {
		t.Fatalf("recusar = %v, status = %q", err, a.status(t, e, id))
	}
}

func TestInterno_DoisAceitesJuntosExecutamUmaVez(t *testing.T) {
	a := novoInterno(t, classificou("agenda", 0.9))
	e := a.equipe(t)
	ex, id := a.propostaDeAcao(t, e)
	var wg sync.WaitGroup
	erros := make([]error, 2)
	for i := range erros {
		wg.Go(func() {
			_, erros[i] = a.cartoes().AceitarProposta(t.Context(), quem(e.tenant, e.usuario), id, Complemento{})
		})
	}
	wg.Wait()
	if ex.executou() != 1 || a.status(t, e, id) != internaAceita {
		t.Fatalf("execuções = %d, status = %q, erros = %v", ex.executou(), a.status(t, e, id), erros)
	}
	for _, err := range erros { // quem perdeu vê a aceita ou "já comecei"
		if _, ok := errors.AsType[*naoFeita](err); err != nil && !ok {
			t.Fatalf("erros = %v", erros)
		}
	}
}

// A ação deu erro com a página já fechada: o cartão é liberado assim mesmo e a próxima confirmação executa.
func TestInterno_AcaoQueFalhouExecutaNaProxima(t *testing.T) {
	a := novoInterno(t, classificou("agenda", 0.9))
	e := a.equipe(t)
	ex, id := a.propostaDeAcao(t, e)
	ctx, fecharPagina := context.WithCancel(t.Context())
	ex.erroExec, ex.durante = errors.New("agenda fora do ar"), fecharPagina
	if _, err := a.cartoes().AceitarProposta(ctx, quem(e.tenant, e.usuario), id, Complemento{}); !errors.Is(err, ex.erroExec) || a.status(t, e, id) != internaAberta {
		t.Fatalf("falha = %v, status = %q", err, a.status(t, e, id))
	}
	ex.erroExec, ex.durante = nil, nil
	if _, err := a.cartoes().AceitarProposta(t.Context(), quem(e.tenant, e.usuario), id, Complemento{}); err != nil || ex.executou() != 1 {
		t.Fatalf("próxima = %v, execuções = %d", err, ex.executou())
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
