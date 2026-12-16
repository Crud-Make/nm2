package orquestrador

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Recuperação do job e casos de borda da spec 057-A (revisão).

// pedidoAberto grava o pedido como se a tentativa anterior tivesse caído antes de responder.
func (a ambienteInterno) pedidoAberto(t *testing.T, e equipeInterna, idade string) db.PedidosAgenteInterno {
	t.Helper()
	p, err := db.New(a.pool).CriarPedidoInterno(t.Context(), db.CriarPedidoInternoParams{TenantID: e.tenant,
		UsuarioID: e.usuario, ConversaID: e.conversa, MensagemID: e.mensagem})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.pool.Exec(t.Context(), `UPDATE pedidos_agente_interno SET criada_em = now() - $3::interval
		WHERE tenant_id = $1 AND id = $2`, e.tenant, p.ID, idade); err != nil {
		t.Fatal(err)
	}
	return p
}

// Job repetido (spec 057-A, PR #604): o pedido aberto é processado de novo e responde normalmente.
func TestInterno_RetomaPedidoQueCaiuSemResposta(t *testing.T) {
	a := novoInterno(t, classificou("financeiro", 0.9))
	e := a.equipe(t)
	a.financeiro.resposta = equipe.Resposta{Texto: "Você recebeu R$ 10."}
	a.pedidoAberto(t, e, "30 seconds")
	repetido := eventos.ComTentativa(t.Context(), false)
	if err := a.n.Responder(repetido, recebidoDe(e, pgtype.UUID{})); !errors.Is(err, errPedidoEmAndamento) {
		t.Fatalf("pedido recente sem resposta = %v, quer erro para o River tentar depois", err)
	}
	if _, err := a.pool.Exec(t.Context(), `UPDATE pedidos_agente_interno SET criada_em = now() - interval '3 minutes'
		WHERE tenant_id = $1`, e.tenant); err != nil {
		t.Fatal(err)
	}
	if err := a.n.Responder(repetido, recebidoDe(e, pgtype.UUID{})); err != nil {
		t.Fatal(err)
	}
	if got := a.respostas(t, e); !slices.Equal(got, []string{"Você recebeu R$ 10."}) {
		t.Fatalf("respostas = %q", got)
	}
	if _, resultado := a.pedido(t, e); resultado.String != resultadoRespondeu {
		t.Fatalf("resultado = %v", resultado)
	}
}

// Job interrompido não responde falha; só a última tentativa responde que não deu.
func TestInterno_InterrompidoSoFalhaNaUltimaTentativa(t *testing.T) {
	a := novoInterno(t)
	e := a.equipe(t)
	p := a.pedidoAberto(t, e, "3 minutes")
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	r := recebidoDe(e, pgtype.UUID{})
	if err := a.n.processar(eventos.ComTentativa(ctx, false), p, r); !errors.Is(err, context.Canceled) {
		t.Fatalf("interrompido = %v, quer context.Canceled", err)
	}
	if got := a.respostas(t, e); len(got) != 0 {
		t.Fatalf("interrompido respondeu %q", got)
	}
	if err := a.n.processar(eventos.ComTentativa(ctx, true), p, r); err != nil {
		t.Fatal(err)
	}
	if got := a.respostas(t, e); !slices.Equal(got, []string{textoFalhou}) {
		t.Fatalf("última tentativa = %q", got)
	}
}

// Resposta gravada antes da interrupção: a repetição não responde de novo nem chama o modelo.
func TestInterno_RepeticaoDoRespondidoNaoDuplica(t *testing.T) {
	a := novoInterno(t, classificou("financeiro", 0.9))
	e := a.equipe(t)
	a.financeiro.resposta = equipe.Resposta{Texto: "Você recebeu R$ 10."}
	a.perguntar(t, e)
	chamadas := len(a.modelo.Pedidos())
	if err := a.n.Responder(eventos.ComTentativa(t.Context(), false), recebidoDe(e, pgtype.UUID{})); err != nil {
		t.Fatal(err)
	}
	if got := a.respostas(t, e); len(got) != 1 || len(a.modelo.Pedidos()) != chamadas || a.financeiro.chamadas() != 1 {
		t.Fatalf("respostas = %q, modelo %d→%d, agente %d", got, chamadas, len(a.modelo.Pedidos()), a.financeiro.chamadas())
	}
}

func TestInterno_FecharDuasVezesRespondeUmaVez(t *testing.T) {
	a := novoInterno(t)
	e := a.equipe(t)
	p := a.pedidoAberto(t, e, "0 seconds")
	for range 2 {
		if err := a.n.fechar(t.Context(), p, saida{resultado: resultadoRespondeu, texto: "oi"}); err != nil {
			t.Fatal(err)
		}
	}
	if got := a.respostas(t, e); len(got) != 1 {
		t.Fatalf("respostas = %q, quer 1", got)
	}
}

func TestInterno_EventoSemIDsCancelaOJob(t *testing.T) {
	a := novoInterno(t)
	err := a.n.Responder(t.Context(), eventos.Recebido{Dados: eventos.Dados{}})
	if _, cancelado := errors.AsType[*river.JobCancelError](err); !cancelado {
		t.Fatalf("evento sem ids = %v, quer river.JobCancel", err)
	}
}

// tarefaDe grava uma tarefa do escritório, como a que o agente de Tarefas criaria.
func (a ambienteInterno) tarefaDe(t *testing.T, e equipeInterna) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	a.scan(t, `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id) VALUES ($1, 'Ligar para o perito',
		'pessoa', $2) RETURNING id`, &id, e.tenant, e.outro)
	return id
}

func TestInterno_AgenteCriouGravaPropostaAceitaMesmoComErro(t *testing.T) {
	for _, caso := range []struct {
		nome  string
		texto string
		erro  error
		quer  string
	}{{"sem erro", "Criei: Ligar para o perito.", nil, "Criei: Ligar para o perito."}, {"erro depois de criar", "", ia.ErrIndisponivel, textoCriou}} {
		t.Run(caso.nome, func(t *testing.T) {
			a := novoInterno(t, classificou("tarefas", 0.9))
			e := a.equipe(t)
			tarefaID := a.tarefaDe(t, e)
			a.tarefas.resposta, a.tarefas.erro = equipe.Resposta{Texto: caso.texto, TarefaCriada: tarefaID}, caso.erro
			a.perguntar(t, e)
			if got := a.respostas(t, e); !slices.Equal(got, []string{caso.quer}) {
				t.Fatalf("respostas = %q", got)
			}
			if _, resultado := a.pedido(t, e); resultado.String != resultadoCriou {
				t.Fatalf("resultado = %v", resultado)
			}
			p, err := a.n.VerProposta(t.Context(), quem(e.tenant, e.usuario), a.propostaDaConversa(t, e))
			if err != nil || p.Status != internaAceita || p.TarefaID != tarefaID.String() || p.Rascunho.Descricao != "Ligar para o perito" ||
				p.Rascunho.Responsavel == nil || p.Rascunho.Responsavel.ID != e.outro.String() {
				t.Fatalf("cartão = %+v, %v", p, err)
			}
		})
	}
}

func TestInterno_PropostaComErroDoModeloViraCartao(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	a.tarefas.resposta = equipe.Resposta{Proposta: &equipe.PropostaNova{Rascunho: equipe.Rascunho{Descricao: "Ligar"},
		Faltando: []string{equipe.FaltaPrazo}}}
	a.tarefas.erro = ia.ErrIndisponivel
	a.perguntar(t, e)
	if got := a.respostas(t, e); !slices.Equal(got, []string{textoPropos}) || !a.propostaDaConversa(t, e).Valid {
		t.Fatalf("respostas = %q", got)
	}
}

func TestInterno_AceitarVencidaAntesDaVarredura(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	id := a.proposta(t, e)
	if _, err := a.pool.Exec(t.Context(), `UPDATE propostas_agente_interno SET criada_em = now() - interval '8 days'
		WHERE tenant_id = $1 AND id = $2`, e.tenant, id); err != nil {
		t.Fatal(err)
	}
	resp := e.outro.String()
	if _, err := a.n.AceitarProposta(t.Context(), quem(e.tenant, e.usuario), id, Complemento{ResponsavelID: &resp}); !errors.Is(err, ErrPropostaFechada) {
		t.Fatalf("aceitar vencida = %v, quer 409", err)
	}
	if n := a.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1`, e.tenant); n != 0 {
		t.Fatalf("criou %d tarefas da proposta vencida", n)
	}
}
