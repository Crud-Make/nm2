package proposta

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// Teste que prova da spec 044 e cenários 9 a 13, contra o Postgres.

func TestPropor_UmaPropostaPorFatoSemExecutar(t *testing.T) {
	a := novoAmbiente(t)
	e := a.escritorio(t, true)
	a.mensagem(t, e)
	a.mensagem(t, e) // cenário 11: repetir não duplica
	if n := a.contar(t, `SELECT count(*) FROM propostas WHERE tenant_id = $1 AND status = 'aberta'`, e.tenant); n != 2 {
		t.Fatalf("propostas abertas = %d, quer 2 (R1 e R2)", n)
	}
	if n := a.contar(t, `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'proposta_do_agente' AND status = 'aberto'`, e.tenant); n != 2 {
		t.Fatalf("avisos proposta_do_agente = %d, quer 2", n)
	}
	if n := a.contar(t, `SELECT count(*) FROM decisoes_orquestrador WHERE tenant_id = $1 AND resultado = 'propos'`, e.tenant); n != 2 {
		t.Fatalf("decisões propos = %d", n)
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'proposta.criada.v1'`, e.tenant); n != 2 {
		t.Fatalf("eventos proposta.criada.v1 = %d", n)
	}
	if a.env.total() != 0 {
		t.Fatal("propor executou ação sem aprovação")
	}
}

func TestPropor_SemPastaNadaAFazer(t *testing.T) {
	a := novoAmbiente(t)
	e := a.escritorio(t, false)
	a.mensagem(t, e)
	if n := a.contar(t, `SELECT count(*) FROM propostas WHERE tenant_id = $1`, e.tenant); n != 0 {
		t.Fatalf("propôs %d sem pasta (cenário 9)", n)
	}
	if n := a.contar(t, `SELECT count(*) FROM decisoes_orquestrador WHERE tenant_id = $1 AND resultado = 'nada_a_fazer'`, e.tenant); n != 2 {
		t.Fatalf("decisões nada_a_fazer = %d, quer 2", n)
	}
}

func TestAprovar_AudienciaPerguntaUmaVez(t *testing.T) {
	a := novoAmbiente(t)
	e := a.escritorio(t, true)
	a.mensagem(t, e)
	id := a.proposta(t, e, RegraAudiencia)
	p, err := a.m.Aprovar(t.Context(), e.tenant, e.usuario, id)
	if err != nil || p.Status != statusAprovada || p.DecididaPor == nil || p.DecididaPor.Nome != "Dra. Ana" {
		t.Fatalf("aprovar = %+v, %v", p, err)
	}
	if a.env.total() != 1 || !strings.HasPrefix(a.env.pedidos[0].Texto, "Olá! Sua audiência está marcada para ") ||
		a.env.pedidos[0].Chave != id || a.env.pedidos[0].Conversa != e.conversa {
		t.Fatalf("envio = %+v", a.env.pedidos)
	}
	if _, err := a.m.Aprovar(t.Context(), e.tenant, e.usuario, id); err != nil || a.env.total() != 1 {
		t.Fatalf("repetir o aprovar: %v, envios %d", err, a.env.total())
	}
	if _, err := a.m.Aprovar(t.Context(), e.tenant, e.outro, id); !errors.Is(err, ErrJaDecidida) {
		t.Fatalf("outro aprovando depois = %v, quer ErrJaDecidida", err)
	}
	if n := a.contar(t, `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'proposta_do_agente' AND ref_id = $2
		AND status = 'aberto'`, e.tenant, id); n != 0 {
		t.Fatal("aviso da proposta continua aberto")
	}
	a.mensagem(t, e) // a resposta do cliente não propõe de novo a mesma audiência
	if n := a.contar(t, `SELECT count(*) FROM propostas WHERE tenant_id = $1 AND regra = $2`, e.tenant, RegraAudiencia); n != 1 {
		t.Fatalf("propostas da audiência = %d depois de aprovada", n)
	}
}

func TestAprovar_PrazoAbreAvisoEConcorrenciaSoUm(t *testing.T) {
	a := novoAmbiente(t)
	e := a.escritorio(t, true)
	a.mensagem(t, e)
	id := a.proposta(t, e, RegraPrazo)
	var wg sync.WaitGroup
	erros := make([]error, 2)
	for i, quem := range []pgtype.UUID{e.usuario, e.outro} {
		wg.Go(func() { _, erros[i] = a.m.Aprovar(t.Context(), e.tenant, quem, id) })
	}
	wg.Wait()
	if (erros[0] == nil) == (erros[1] == nil) || !errors.Is(errors.Join(erros...), ErrJaDecidida) {
		t.Fatalf("cenário 12: erros = %v", erros)
	}
	if n := a.contar(t, `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'prazo_vencendo' AND ref_id = $2`,
		e.tenant, e.processo); n != 1 {
		t.Fatalf("avisos de prazo = %d, quer 1", n)
	}
	// Spec 045, item 10: aprovar a R2 cria a tarefa do prazo, uma só, com a origem orquestrador.
	if n := a.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND origem = 'orquestrador'
		AND chave_origem = 'prazo:' || $2::text AND prioridade = 'alta'`, e.tenant, e.prazo); n != 1 {
		t.Fatalf("tarefas do prazo = %d, quer 1", n)
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'proposta.aprovada.v1'`, e.tenant); n != 1 {
		t.Fatalf("eventos aprovada = %d", n)
	}
}

func TestRecusar_NaoProponDeNovo(t *testing.T) {
	a := novoAmbiente(t)
	e := a.escritorio(t, true)
	a.mensagem(t, e)
	id := a.proposta(t, e, RegraAudiencia)
	if _, err := a.m.Recusar(t.Context(), e.tenant, e.usuario, id, strings.Repeat("x", 301)); !errors.Is(err, ErrMotivoLongo) {
		t.Fatalf("motivo de 301 = %v", err)
	}
	p, err := a.m.Recusar(t.Context(), e.tenant, e.usuario, id, "cliente já confirmou por telefone")
	if err != nil || p.Status != statusRecusada || p.MotivoRecusa == "" {
		t.Fatalf("recusar = %+v, %v", p, err)
	}
	a.mensagem(t, e)
	if n := a.contar(t, `SELECT count(*) FROM propostas WHERE tenant_id = $1 AND regra = $2`, e.tenant, RegraAudiencia); n != 1 {
		t.Fatalf("propôs de novo depois de recusada: %d", n)
	}
	if a.env.total() != 0 {
		t.Fatal("recusar executou")
	}
}

func TestAprovar_FatoMudouNaoSeAplica(t *testing.T) {
	a := novoAmbiente(t)
	e := a.escritorio(t, true)
	a.mensagem(t, e)
	id := a.proposta(t, e, RegraAudiencia)
	if _, err := a.pool.Exec(t.Context(), `UPDATE audiencias SET data_hora = data_hora + interval '2 days' WHERE id = $1`, e.audiencia); err != nil {
		t.Fatal(err)
	}
	p, err := a.m.Aprovar(t.Context(), e.tenant, e.usuario, id)
	if err != nil || p.Status != statusNaoSeAplica || a.env.total() != 0 {
		t.Fatalf("cenário 13: %+v, %v, envios %d", p, err, a.env.total())
	}
}

func TestAprovar_JanelaFechadaNaoSeAplica(t *testing.T) {
	a := novoAmbiente(t)
	a.env.erro = conversa.ErrJanelaFechada
	e := a.escritorio(t, true)
	a.mensagem(t, e)
	p, err := a.m.Aprovar(t.Context(), e.tenant, e.usuario, a.proposta(t, e, RegraAudiencia))
	if err != nil || p.Status != statusNaoSeAplica || p.MotivoRecusa != motivoJanelaFechada {
		t.Fatalf("janela fechada: %+v, %v", p, err)
	}
}

func TestPropostas_TenantBNaoVeNemDecide(t *testing.T) {
	a := novoAmbiente(t)
	ea, eb := a.escritorio(t, true), a.escritorio(t, true)
	a.mensagem(t, ea)
	id := a.proposta(t, ea, RegraPrazo)
	if lista, err := a.m.Listar(t.Context(), eb.tenant, statusAberta, ea.conversa); err != nil || len(lista) != 0 {
		t.Fatalf("B listou %+v, %v", lista, err)
	}
	if _, err := a.m.Aprovar(t.Context(), eb.tenant, eb.usuario, id); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("B aprovando = %v", err)
	}
	if _, err := a.m.Recusar(t.Context(), eb.tenant, eb.usuario, id, ""); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("B recusando = %v", err)
	}
	if lista, err := a.m.Listar(t.Context(), ea.tenant, statusAberta, ea.conversa); err != nil || len(lista) != 2 {
		t.Fatalf("A listou %d, %v", len(lista), err)
	}
}

func TestLimpador_ApagaSoADecisaoAntigaSemProposta(t *testing.T) {
	a := novoAmbiente(t)
	com, sem, nova := a.escritorio(t, true), a.escritorio(t, false), a.escritorio(t, false)
	for _, e := range []escritorio{com, sem, nova} {
		a.mensagem(t, e)
	}
	if _, err := a.pool.Exec(t.Context(), `UPDATE decisoes_orquestrador SET criada_em = now() - interval '31 days'
		WHERE tenant_id = ANY($1)`, []pgtype.UUID{com.tenant, sem.tenant}); err != nil {
		t.Fatal(err)
	}
	if err := NewLimpador(a.pool).Work(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	for nome, c := range map[string]struct {
		e    escritorio
		quer int
	}{"antiga com proposta": {com, 2}, "antiga sem proposta": {sem, 0}, "nova": {nova, 2}} {
		if n := a.contar(t, `SELECT count(*) FROM decisoes_orquestrador WHERE tenant_id = $1`, c.e.tenant); n != c.quer {
			t.Errorf("%s: sobraram %d, quer %d", nome, n, c.quer)
		}
	}
}
