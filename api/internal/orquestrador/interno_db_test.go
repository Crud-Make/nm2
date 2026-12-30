package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Testes que provam da spec 057-A (Fluxo e Testes), contra o Postgres.

func classificou(dominio string, confianca float64) iateste.Passo {
	p := iateste.Texto(fmt.Sprintf(`{"dominio": %q, "confianca": %v}`, dominio, confianca))
	p.Resposta.Uso.CustoCentavos = 1
	return p
}

func TestInterno_ClassificaEChamaODominioCerto(t *testing.T) {
	a := novoInterno(t, classificou("financeiro", 0.9))
	a.financeiro.resposta = equipe.Resposta{Texto: "Entraram R$ 1.000 este mês.", Ferramentas: []string{"consultar_recebimentos"},
		Uso: ia.Uso{CustoCentavos: 3}}
	a.n.agentes.Leituras = []equipe.LeituraComum{{Ferramenta: ia.Ferramenta{Nome: "ver_comum"}}}
	e := a.equipe(t)
	a.perguntar(t, e)
	if got := a.respostas(t, e); !slices.Equal(got, []string{"Entraram R$ 1.000 este mês."}) {
		t.Fatalf("respostas = %q", got)
	}
	if a.financeiro.chamadas() != 1 || a.analise.chamadas()+a.tarefas.chamadas() != 0 {
		t.Fatal("chamou o agente errado")
	}
	if p := a.financeiro.pedidos[0]; p.Quem.UsuarioID != e.usuario || p.Quem.Papel != sessao.Atendente || len(p.Mensagens) != 1 || len(p.Leituras) != 1 {
		t.Fatalf("pedido ao domínio = %+v", p)
	}
	dominio, resultado := a.pedido(t, e)
	if dominio.String != dominioFinanceiro || resultado.String != resultadoRespondeu {
		t.Fatalf("pedido = %v, %v", dominio, resultado)
	}
	if a.teto.somado != 4 {
		t.Fatalf("gasto somado = %v, quer 4 (classificador + domínio)", a.teto.somado)
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'agente_interno.pergunta.v1'`, e.tenant); n != 1 {
		t.Fatalf("eventos pergunta = %d", n)
	}
}

// O modelo sabe de quem é a conta que pergunta na área, na conversa livre, no coordenador e na área que ele consulta.
func TestInterno_DizDeQuemEAConta(t *testing.T) {
	const conta = `usa a conta de "Bia"`
	t.Run("área", func(t *testing.T) {
		a := novoInterno(t, classificou("financeiro", 0.9))
		a.financeiro.resposta = equipe.Resposta{Texto: "ok"}
		a.perguntar(t, a.equipe(t))
		if p := equipe.Pedir("PROMPT", nil, a.financeiro.pedidos[0]); !strings.Contains(p.Volatil, conta) || strings.Contains(p.Estavel, "Bia") {
			t.Errorf("volátil = %q", p.Volatil)
		}
	})
	t.Run("conversa livre", func(t *testing.T) {
		a := novoInterno(t, classificou("nenhum", 0.9), iateste.Texto("ok"))
		a.perguntar(t, a.equipe(t))
		if ps := a.modelo.Pedidos(); len(ps) != 2 || !strings.Contains(ps[1].Volatil, conta) {
			t.Errorf("pedidos = %+v", ps)
		}
	})
	t.Run("coordenador e a área dele", func(t *testing.T) {
		a := novoInterno(t, aoCoordenador("financeiro"), iateste.Chamadas(consulta(dominioFinanceiro, "f?")), iateste.Texto("ok"))
		a.financeiro.resposta = equipe.Resposta{Texto: "R$ 100"}
		a.n.ComCoordenador()
		a.perguntar(t, a.equipe(t))
		if ps := a.modelo.Pedidos(); len(ps) != 3 || !strings.Contains(ps[1].Volatil, conta) || a.financeiro.chamadas() != 1 || a.financeiro.pedidos[0].Conta != "Bia" {
			t.Errorf("pedidos = %d, áreas = %+v", len(ps), a.financeiro.pedidos)
		}
	})
	t.Run("sem ler o nome, responde do mesmo jeito", func(t *testing.T) {
		a := novoInterno(t, classificou("nenhum", 0.9), iateste.Texto("ok"))
		a.n.pessoas.Donos.Nomes = func(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) {
			return nil, errors.New("fora do ar")
		}
		e := a.equipe(t)
		a.perguntar(t, e)
		if got := a.respostas(t, e); !slices.Equal(got, []string{"ok"}) || strings.Contains(a.modelo.Pedidos()[1].Volatil, "Quem pergunta") {
			t.Errorf("respostas = %q", got)
		}
	})
}

// Spec 064: confiança baixa vira "nenhum" e vai ao chat livre (sem ferramenta nem agente de domínio); o falso sem
// resposta cai no texto fixo.
func TestInterno_NenhumVaiAoChatLivreSemAgente(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.3))
	e := a.equipe(t)
	a.perguntar(t, e)
	if got := a.respostas(t, e); !slices.Equal(got, []string{textoForaDoEscopo}) {
		t.Fatalf("respostas = %q", got)
	}
	ps := a.modelo.Pedidos()
	if a.tarefas.chamadas() != 0 || len(ps) != 2 || ps[0].Modelo != ia.ModeloRapido || ps[1].Modelo != ia.ModeloConversa {
		t.Fatal("confiança baixa chamou agente ou não passou pelo chat livre")
	}
	if dominio, resultado := a.pedido(t, e); dominio.String != dominioNenhum || resultado.String != resultadoForaDoEscopo {
		t.Fatalf("pedido = %v, %v", dominio, resultado)
	}
}

func TestInterno_MesmoEventoDuasVezesRespondeUmaVez(t *testing.T) {
	a := novoInterno(t, classificou("analise", 0.9))
	a.analise.resposta = equipe.Resposta{Texto: "O painel mostra 3 processos novos."}
	e := a.equipe(t)
	a.perguntar(t, e)
	a.perguntar(t, e)
	if got := a.respostas(t, e); len(got) != 1 || a.analise.chamadas() != 1 {
		t.Fatalf("respostas = %q, chamadas = %d", got, a.analise.chamadas())
	}
}

func TestInterno_TetoEstouradoNaoChamaModelo(t *testing.T) {
	a := novoInterno(t)
	a.teto.estourado = true
	e := a.equipe(t)
	a.perguntar(t, e)
	if got := a.respostas(t, e); !slices.Equal(got, []string{textoSemLimite}) || len(a.modelo.Pedidos()) != 0 {
		t.Fatalf("respostas = %q, chamadas ao modelo = %d", got, len(a.modelo.Pedidos()))
	}
	if dominio, resultado := a.pedido(t, e); dominio.Valid || resultado.String != resultadoFalhou {
		t.Fatalf("pedido = %v, %v", dominio, resultado)
	}
}

func TestInterno_FalhaDoProvedorAvisaENaoRepete(t *testing.T) {
	a := novoInterno(t, iateste.Falha(ia.ErrIndisponivel))
	e := a.equipe(t)
	a.perguntar(t, e)
	a.perguntar(t, e)
	if got := a.respostas(t, e); !slices.Equal(got, []string{textoFalhou}) {
		t.Fatalf("respostas = %q", got)
	}
	if _, resultado := a.pedido(t, e); resultado.String != resultadoFalhou {
		t.Fatalf("resultado = %v", resultado)
	}
	a2 := novoInterno(t, classificou("tarefas", 0.9))
	a2.tarefas.erro = ia.ErrIndisponivel
	e2 := a2.equipe(t)
	a2.perguntar(t, e2)
	if dominio, resultado := a2.pedido(t, e2); dominio.String != dominioTarefas || resultado.String != resultadoFalhou {
		t.Fatalf("falha do domínio = %v, %v", dominio, resultado)
	}
}

// Spec 025, cenário 13: a chave do provedor diz a causa e a quem pedir, na classificação, no domínio e na conversa livre.
func TestInterno_ChaveDoProvedorDizACausa(t *testing.T) {
	semCredito := fmt.Errorf("%w: status 402 insufficient_quota", ia.ErrChaveRecusada)
	recusada := fmt.Errorf("%w: status 401 invalid_api_key", ia.ErrChaveRecusada)
	casos := []struct {
		nome        string
		roteiro     []iateste.Passo
		erroDominio error
		quero       string
	}{
		{"classificação sem crédito", []iateste.Passo{iateste.Falha(semCredito)}, nil, textoSemCredito},
		{"classificação sem chave", []iateste.Passo{iateste.Falha(ia.ErrChaveRecusada)}, nil, textoSemChave},
		{"domínio sem crédito", []iateste.Passo{classificou("tarefas", 0.9)}, fmt.Errorf("conversar com o modelo: %w", semCredito), textoSemCredito},
		{"domínio recusada", []iateste.Passo{classificou("tarefas", 0.9)}, recusada, textoSemChave},
		{"livre sem crédito", []iateste.Passo{classificou("nenhum", 0.9), iateste.Falha(semCredito)}, nil, textoSemCredito},
		{"livre recusada", []iateste.Passo{classificou("nenhum", 0.9), iateste.Falha(recusada)}, nil, textoSemChave},
	}
	for _, c := range casos {
		a := novoInterno(t, c.roteiro...)
		a.tarefas.erro = c.erroDominio
		e := a.equipe(t)
		a.perguntar(t, e)
		if got := a.respostas(t, e); !slices.Equal(got, []string{c.quero}) {
			t.Errorf("%s: respostas = %q, quero %q", c.nome, got, c.quero)
		}
		if _, resultado := a.pedido(t, e); resultado.String != resultadoFalhou {
			t.Errorf("%s: resultado = %v, quero falhou", c.nome, resultado)
		}
	}
	a := novoInterno(t, classificou("nenhum", 0.9), iateste.Falha(ia.ErrIndisponivel)) // passageiro: o texto de antes
	e := a.equipe(t)
	a.perguntar(t, e)
	if got := a.respostas(t, e); !slices.Equal(got, []string{textoForaDoEscopo}) {
		t.Errorf("livre indisponível: respostas = %q", got)
	}
}

// Proposta montada antes de a chave falhar continua valendo.
func TestInterno_PropostaValeComChaveRecusada(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	a.tarefas.erro = ia.ErrChaveRecusada
	e := a.equipe(t)
	a.proposta(t, e)
	if got := a.respostas(t, e); !slices.Equal(got, []string{textoPropos}) {
		t.Errorf("respostas = %q, quero o texto da proposta", got)
	}
}

// cartoes monta na hora: os testes trocam a.n.agentes depois de criar o Interno.
func (a ambienteInterno) cartoes() Cartoes { return NovosCartoes(a.n.pool, a.n.agentes, a.n.pessoas) }

// proposta faz o agente de Tarefas propor uma tarefa sem responsável e devolve o id do cartão.
func (a ambienteInterno) proposta(t *testing.T, e equipeInterna) pgtype.UUID {
	t.Helper()
	prazo := time.Now().Add(48 * time.Hour)
	a.tarefas.resposta = equipe.Resposta{Texto: "Confira a tarefa.", Proposta: &equipe.PropostaNova{
		Rascunho: equipe.Rascunho{Descricao: "Ligar para o perito", Prazo: &prazo}, Faltando: []string{equipe.FaltaResponsavel}}}
	a.perguntar(t, e)
	id := a.propostaDaConversa(t, e)
	if !id.Valid {
		t.Fatal("resposta sem cartão")
	}
	return id
}

func TestInterno_PropostaSoParaQuemPediu(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	id := a.proposta(t, e)
	p, err := a.cartoes().VerProposta(t.Context(), quem(e.tenant, e.usuario), id)
	if err != nil || p.Status != internaAberta || !slices.Equal(p.Faltando, []string{"responsavel"}) || p.Rascunho.Descricao != "Ligar para o perito" {
		t.Fatalf("ver = %+v, %v", p, err)
	}
	if _, err := a.cartoes().VerProposta(t.Context(), quem(e.tenant, e.outro), id); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("outro usuário = %v", err)
	}
	b := a.equipe(t)
	if _, err := a.cartoes().VerProposta(t.Context(), quem(b.tenant, b.usuario), id); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("outro escritório = %v", err)
	}
	if _, err := a.cartoes().AceitarProposta(t.Context(), quem(e.tenant, e.outro), id, Complemento{}); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("outro aceitando = %v", err)
	}
	if dominio, resultado := a.pedido(t, e); dominio.String != dominioTarefas || resultado.String != resultadoPropos {
		t.Fatalf("pedido = %v, %v", dominio, resultado)
	}
}

func TestInterno_AceitarFaltandoDadoNaoCriaEDuasVezesDevolveAMesma(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	id := a.proposta(t, e)
	eu := quem(e.tenant, e.usuario)
	if _, err := a.cartoes().AceitarProposta(t.Context(), eu, id, Complemento{}); !errors.Is(err, ErrFaltaDado) {
		t.Fatalf("sem responsável = %v, quer ErrFaltaDado", err)
	}
	if n := a.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1`, e.tenant); n != 0 {
		t.Fatalf("criou %d tarefas sem o clique completo", n)
	}
	resp := e.outro.String()
	um, err := a.cartoes().AceitarProposta(t.Context(), eu, id, Complemento{ResponsavelID: &resp})
	if err != nil || um.Proposta.Status != internaAceita || um.Tarefa.Origem != "agente_interno" || um.Proposta.TarefaID != um.Tarefa.ID {
		t.Fatalf("aceitar = %+v, %v", um, err)
	}
	dois, err := a.cartoes().AceitarProposta(t.Context(), eu, id, Complemento{})
	if err != nil || dois.Tarefa.ID != um.Tarefa.ID {
		t.Fatalf("repetir = %+v, %v", dois, err)
	}
	if _, err := a.cartoes().RecusarProposta(t.Context(), eu, id); !errors.Is(err, ErrPropostaFechada) {
		t.Fatalf("recusar aceita = %v, quer 409", err)
	}
	if n := a.contar(t, `SELECT count(*) FROM tarefas WHERE tenant_id = $1`, e.tenant); n != 1 {
		t.Fatalf("tarefas = %d", n)
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'agente_interno.proposta_aceita.v1'`, e.tenant); n != 1 {
		t.Fatalf("eventos aceita = %d", n)
	}
}

func TestInterno_RecusarEExpirar(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	id := a.proposta(t, e)
	eu := quem(e.tenant, e.usuario)
	um, err := a.cartoes().RecusarProposta(t.Context(), eu, id)
	if err != nil || um.Status != internaRecusada || um.DecididaEm == nil {
		t.Fatalf("recusar = %+v, %v", um, err)
	}
	if dois, err := a.cartoes().RecusarProposta(t.Context(), eu, id); err != nil || dois.Status != internaRecusada {
		t.Fatalf("repetir = %+v, %v", dois, err)
	}
	if _, err := a.cartoes().AceitarProposta(t.Context(), eu, id, Complemento{}); !errors.Is(err, ErrPropostaFechada) {
		t.Fatalf("aceitar recusada = %v, quer 409", err)
	}
	if n := a.contar(t, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'agente_interno.proposta_rejeitada.v1'`, e.tenant); n != 1 {
		t.Fatalf("eventos rejeitada = %d", n)
	}
	velha := novoInterno(t, classificou("tarefas", 0.9))
	ev := velha.equipe(t)
	idVelha := velha.proposta(t, ev)
	if _, err := velha.pool.Exec(t.Context(), `UPDATE propostas_agente_interno SET criada_em = now() - interval '8 days'
		WHERE tenant_id = $1 AND id = $2`, ev.tenant, idVelha); err != nil {
		t.Fatal(err)
	}
	if err := NewLimpador(velha.pool).Work(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if p, err := velha.cartoes().VerProposta(t.Context(), quem(ev.tenant, ev.usuario), idVelha); err != nil || p.Status != "expirada" {
		t.Fatalf("depois da limpeza = %+v, %v", p, err)
	}
}
