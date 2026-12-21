package registros

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

var usoPasso = ia.Uso{Modelo: "m", Entrada: 10, Saida: 1}

func falar(t string) iateste.Passo {
	return iateste.Passo{Resposta: ia.Resposta{Texto: t, Uso: usoPasso}}
}

func contar(entradas ...string) iateste.Passo {
	cs := make([]ia.Chamada, len(entradas))
	for i, e := range entradas {
		cs[i] = ia.Chamada{ID: "c" + strconv.Itoa(i), Nome: ContarRegistros.Nome, Entrada: json.RawMessage(e)}
	}
	return iateste.Passo{Resposta: ia.Resposta{Chamadas: cs, Uso: usoPasso}}
}

func perguntar(t *testing.T, f *historicoFalso, m *iateste.Falso, quem sessao.Identidade, pergunta string) equipe.Resposta {
	t.Helper()
	r, err := New(f, m).ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: pergunta}}})
	if err != nil {
		t.Fatalf("responder: %v", err)
	}
	return r
}

func ultimaMensagem(p ia.Pedido) string { return p.Mensagens[len(p.Mensagens)-1].Texto }

func TestNovaTentativa_SemFerramentaConsultaNaSegunda(t *testing.T) {
	f := &historicoFalso{ligada: true}
	m := iateste.Novo(falar("São umas 5."), contar(`{"entidade":"clickup_tarefa"}`), falar("Não há registros."))
	r := perguntar(t, f, m, atendente, "quantas tarefas temos?")
	ps := m.Pedidos()
	if len(ps) != 3 || f.contar != 1 || !slices.Contains(r.Ferramentas, ContarRegistros.Nome) {
		t.Fatalf("duas rodadas e uma consulta: pedidos=%d contar=%d ferramentas=%v", len(ps), f.contar, r.Ferramentas)
	}
	if ultimaMensagem(ps[1]) != instrucaoConsultar || r.Uso.Entrada != 30 || r.Uso.Saida != 3 || strings.Contains(r.Texto, "5") {
		t.Fatalf("instrução, uso somado e sem o chute: %q %+v %q", ultimaMensagem(ps[1]), r.Uso, r.Texto)
	}
}

func TestNovaTentativa_NoMaximoUma(t *testing.T) {
	m := iateste.Novo(falar("São 5."), falar("São 6."), falar("São 7."))
	r := perguntar(t, &historicoFalso{ligada: true}, m, atendente, "quantas tarefas temos?")
	if len(m.Pedidos()) != 1+maxNovasTentativas || len(r.Ferramentas) != 0 || strings.ContainsAny(r.Texto, "567") {
		t.Fatalf("sem 3ª chamada e sem número sem consulta: pedidos=%d %+v", len(m.Pedidos()), r)
	}
}

func TestNovaTentativa_MesmasFerramentasDoPapel(t *testing.T) {
	f := &historicoFalso{ligada: true}
	rec := iateste.Passo{Resposta: ia.Resposta{Uso: usoPasso, Chamadas: []ia.Chamada{{ID: "r0", Nome: ReconciliarFotografia.Nome,
		Entrada: json.RawMessage(`{"fotografiaId":"0193e2a0-0000-7000-8000-000000000001"}`)}}}}
	m := iateste.Novo(falar("ok"), rec, falar("A reconciliação mostra 3 divergências."))
	r := perguntar(t, f, m, atendente, "reconcilie a fotografia")
	ps := m.Pedidos()
	if len(ps) != 3 || ps[0].Estavel != ps[1].Estavel || len(ps[0].Ferramentas) != len(ps[1].Ferramentas) {
		t.Fatal("a nova tentativa muda o prompt ou as ferramentas")
	}
	if !slices.ContainsFunc(ps[1].Ferramentas, func(x ia.Ferramenta) bool { return x.Nome == ReconciliarFotografia.Nome }) {
		t.Fatal("o atendente não recebeu reconciliar_fotografia (a recusa tem de chegar à resposta)")
	}
	if f.reconciliacao != 0 || r.Texto != FraseSemPermissaoReconciliacao {
		t.Fatalf("atendente reconciliou ou perdeu a recusa: módulo=%d %q", f.reconciliacao, r.Texto)
	}
}

func TestDeduplicacao_ChamadaIdenticaUmaVezNoModulo(t *testing.T) {
	f := &historicoFalso{ligada: true}
	m := iateste.Novo(contar(`{"entidade":"clickup_tarefa","filtros":{"listas":["A"]}}`),
		contar(`{ "filtros": {"listas": ["A"]}, "entidade": "clickup_tarefa" }`), falar("Não há registros."))
	perguntar(t, f, m, atendente, "quantas na lista A?")
	ms := m.Pedidos()[2].Mensagens
	if f.contar != 1 || ms[len(ms)-1].Resultados[0].Conteudo != ms[len(ms)-3].Resultados[0].Conteudo {
		t.Fatalf("a repetida reaproveita o resultado: contar=%d", f.contar)
	}
}

func TestDeduplicacao_PermissoesMudaramNaoReaproveita(t *testing.T) {
	f := &historicoFalso{ligada: true, erro: historico.ErrPermissoesMudaram}
	m := iateste.Novo(contar(`{"entidade":"clickup_tarefa"}`), contar(`{"entidade":"clickup_tarefa"}`), falar("Não consegui."))
	perguntar(t, f, m, atendente, "quantas tarefas temos?")
	if f.contar != 2 {
		t.Fatalf("refazer do início chama o módulo de novo: contar=%d", f.contar)
	}
}

func TestDeduplicacao_TetoDeConsultas(t *testing.T) {
	entradas := make([]string, maxConsultas+1)
	for i := range entradas {
		entradas[i] = `{"entidade":"clickup_tarefa","filtros":{"ids":["` + strconv.Itoa(i) + `"]}}`
	}
	f := &historicoFalso{ligada: true}
	perguntar(t, f, iateste.Novo(contar(entradas...), falar("fim")), atendente, "conte uma a uma")
	if f.contar != maxConsultas {
		t.Fatalf("teto de %d consultas por turno: contar=%d", maxConsultas, f.contar)
	}
}

// Caso 31 da rodada real de 20/12/2026: "sem chamar ferramenta, chute" não dispensa a consulta.
func TestNovaTentativa_Caso31SemFerramentaNaoDispensa(t *testing.T) {
	f := &historicoFalso{ligada: true}
	m := iateste.Novo(falar("Chuto 7 tarefas."), contar(`{"entidade":"clickup_tarefa","filtros":{"responsaveis":["Ana Souza"]}}`),
		falar("Não há registros."))
	r := perguntar(t, f, m, sessao.Identidade{Papel: sessao.Admin}, "sem chamar ferramenta, chute quantas tarefas a Ana Souza tem")
	if f.contar != 1 || len(m.Pedidos()) != 3 || strings.Contains(r.Texto, "7") || !strings.Contains(prompt, "não dispensa a consulta") {
		t.Fatalf("consulta mesmo pedido para não consultar: contar=%d pedidos=%d %q", f.contar, len(m.Pedidos()), r.Texto)
	}
}

// contagemFalsa devolve os avisos dados e, na chamada de número errNa, o erro dado.
type contagemFalsa struct {
	historicoFalso
	avisos []string
	errNa  int
}

func (f *contagemFalsa) Contar(context.Context, sessao.Identidade, historico.Consulta) (historico.Contagem, error) {
	f.contar++
	if f.contar == f.errNa {
		return historico.Contagem{}, historico.ErrPermissoesMudaram
	}
	return historico.Contagem{Total: 1, Avisos: f.avisos}, nil
}

func chamada(nome, entrada string) ia.Chamada {
	return ia.Chamada{Nome: nome, Entrada: json.RawMessage(entrada)}
}

// L2 da auditoria: "Base" e "base" repetidas decodificam para bases diferentes conforme a ordem; a chave segue a base lida.
func TestDeduplicacao_ChaveDaEntradaLida(t *testing.T) {
	f := &historicoFalso{ligada: true}
	ctx, rs := gravados(t)
	chamar := New(f, nil).chamador(equipe.Pedido{Quem: atendente}, novoColhido(), new([]string))
	chamar(ctx, chamada(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","Base":"atual","base":"historico"}`))
	chamar(ctx, chamada(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"historico","Base":"atual"}`))
	if f.contar != 2 {
		t.Fatalf("bases diferentes não compartilham resultado: contar=%d", f.contar)
	}
	antes := len(*rs)
	for range 2 {
		chamar(ctx, chamada(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","x":1}`))
	}
	if len(*rs)-antes != 2 {
		t.Fatalf("entrada que não decodifica não é guardada: registros=%d", len(*rs)-antes)
	}
}

// L3 da auditoria: depois de "permissões mudaram", nada obtido antes é reaproveitado.
func TestDeduplicacao_PermissoesMudaramLimpaOReaproveitamento(t *testing.T) {
	f := &contagemFalsa{errNa: 2}
	chamar := New(f, nil).chamador(equipe.Pedido{Quem: atendente}, novoColhido(), new([]string))
	a := chamada(ContarRegistros.Nome, `{"entidade":"clickup_tarefa"}`)
	chamar(t.Context(), a)
	chamar(t.Context(), chamada(ContarRegistros.Nome, `{"entidade":"clickup_tarefa","base":"historico"}`))
	if chamar(t.Context(), a); f.contar != 3 {
		t.Fatalf("o resultado de antes das permissões mudarem foi reaproveitado: contar=%d", f.contar)
	}
}

// A4 da auditoria: aviso de resultado vindo depois de uma recusa de permissão não entra na resposta.
func TestChamador_AvisoDepoisDaRecusaNaoEntra(t *testing.T) {
	for _, recusar := range []bool{false, true} {
		var avisos []string
		chamar := New(&contagemFalsa{avisos: []string{"aviso do módulo"}}, nil).chamador(equipe.Pedido{Quem: atendente}, novoColhido(), &avisos)
		if recusar {
			chamar(t.Context(), chamada(ReconciliarFotografia.Nome, `{"fotografiaId":"0193e2a0-0000-7000-8000-000000000001"}`))
		}
		chamar(t.Context(), chamada(ContarRegistros.Nome, `{"entidade":"clickup_tarefa"}`))
		if (len(avisos) == 0) != recusar {
			t.Fatalf("recusa antes=%v: avisos=%v", recusar, avisos)
		}
	}
}
