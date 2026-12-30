package painel

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func (m *mesaOperacao) verPedido(t *testing.T, quem string, p PedidoDaOperacao) Operacao {
	t.Helper()
	v, err := m.op.Ver(t.Context(), m.sessoes[quem], m.agora, p)
	if err != nil {
		t.Fatalf("%s/%+v: %v", quem, p, err)
	}
	return v
}

func (m *mesaOperacao) recusa(t *testing.T, quem string, p PedidoDaOperacao, trecho string) {
	t.Helper()
	var recusa RecusaDaOperacao
	if _, err := m.op.Ver(t.Context(), m.sessoes[quem], m.agora, p); !errors.As(err, &recusa) || !strings.Contains(string(recusa), trecho) {
		t.Errorf("%s/%+v: err = %v, quero a recusa com %q", quem, p, err, trecho)
	}
}

// dia é a data de hoje mais n, como o pedido a recebe; meiaNoite é o começo dela em São Paulo.
func (m *mesaOperacao) dia(n int) string {
	return m.agora.In(fusoSP).AddDate(0, 0, n).Format(time.DateOnly)
}

func (m *mesaOperacao) meiaNoite(n int) time.Time {
	return instanteSP(m.agora.In(fusoSP)).AddDate(0, 0, n)
}

// montarPrazos põe em cada parte um item na primeira e na última hora dos dias 3 a 5, um logo antes e um logo depois.
func montarPrazos(t *testing.T) *mesaOperacao {
	t.Helper()
	m := novaMesaOperacao(t)
	ana, beto := m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	contato := inserir(t, m.pool, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, 'Cliente Um') RETURNING id`, m.a)
	pasta := m.pasta(t, m.a, "Cliente Um", ana, nil, false)
	inserir(t, m.pool, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`, m.a, pasta, contato)
	var proc pgtype.UUID
	for i, dias := range []int{-1, 2, 3, 5, 6} {
		proc = m.processo(t, m.a, fmt.Sprintf("%d1111111120268260100", i+1), contato, 1, dias)
	}
	m.processo(t, m.a, "91111111120268260100", nil, 1, 4) // sem ninguém
	umMinuto := time.Minute
	for desc, prazo := range map[string]time.Time{"Vencida": m.agora.Add(-umMinuto), "Véspera": m.meiaNoite(3).Add(-umMinuto), "Primeiro minuto": m.meiaNoite(3),
		"Último minuto": m.meiaNoite(6).Add(-umMinuto), "Dia seguinte": m.meiaNoite(6)} {
		m.tarefaAberta(t, m.a, desc, ana, nil, prazo, "pendente")
	}
	m.tarefaAberta(t, m.a, "Sem prazo", ana, nil, nil, "pendente")
	m.tarefaAberta(t, m.a, "Feita", ana, nil, m.meiaNoite(4), "concluida")
	m.tarefaAberta(t, m.a, "Do Beto", beto, nil, m.meiaNoite(4), "pendente")
	m.tarefaAberta(t, m.a, "De quem saiu", m.inativo, nil, m.meiaNoite(4), "pendente")
	m.tarefaAberta(t, m.sessoes["outro"].TenantID, "Do B", nil, nil, m.meiaNoite(4), "pendente")
	for _, em := range []time.Time{m.agora.Add(-umMinuto), m.meiaNoite(3).Add(-umMinuto), m.meiaNoite(3), m.meiaNoite(6).Add(-umMinuto), m.meiaNoite(6)} {
		m.audiencia(t, pasta, proc, em, ana)
	}
	return m
}

func quandos(p ParteDaOperacao) []string {
	out := make([]string, len(p.Itens))
	for i, it := range p.Itens {
		out[i] = it.Quando
	}
	return out
}

// Spec 116, item 2: os dois dias entram inteiros em São Paulo, só o da pessoa, e o que é de quem saiu é dito à parte.
func TestOperacao_PrazosDaPessoaNoPeriodo(t *testing.T) {
	m := montarPrazos(t)
	dois := PedidoDaOperacao{Assunto: OperacaoPrazos, Pessoa: "Ana", De: m.dia(3), Ate: m.dia(5)}
	v := m.verPedido(t, "admin", dois)
	if len(v.Partes) != 6 || v.Partes[0].Nome != "prazos de processo" || v.Partes[1].Nome != "tarefas com prazo" || v.Partes[2].Nome != "audiências" {
		t.Fatalf("partes = %+v", v.Partes)
	}
	dia := func(n int) string { return m.meiaNoite(n).Format(formatoDia) }
	prazos, tarefas, audiencias := v.Partes[0], v.Partes[1], v.Partes[2]
	if !slices.Equal(quandos(prazos), []string{dia(3), dia(5)}) || prazos.SemResponsavel != 1 || prazos.motivo(motivoAVencer) != 2 {
		t.Errorf("prazos = %+v", prazos)
	}
	conferirNomes(t, "tarefas da Ana", tarefas.Itens, "Primeiro minuto", "Último minuto")
	if tarefas.Total != 2 || tarefas.SemResponsavel != 1 || tarefas.ContinuaEm != 0 {
		t.Errorf("tarefas = %+v", tarefas)
	}
	if !slices.Equal(quandos(audiencias), []string{dia(3) + " 00:00", dia(5) + " 23:59"}) || !strings.Contains(audiencias.Regra, "só de agora em diante") {
		t.Errorf("audiências = %+v", audiencias)
	}
	if quero := "de " + dia(3) + " a " + dia(5); !strings.HasPrefix(v.Janela, quero) {
		t.Errorf("janela = %q, quero %q", v.Janela, quero)
	}
	dois.Pessoa = ""
	todos := m.verPedido(t, "admin", dois)
	if a, b := todos.Partes[0], todos.Partes[1]; a.Total != 3 || b.Total != 4 || !slices.Contains(b.PorPessoa, TotalPorNome{ninguemDefinido, 1}) {
		t.Errorf("o escritório todo = %+v", todos.Partes)
	}
}

// Sem de, o vencido vem depois do que ainda vai vencer; a audiência é sempre de agora em diante.
func TestOperacao_PrazosComOVencido(t *testing.T) {
	m := montarPrazos(t)
	v := m.verPedido(t, "admin", PedidoDaOperacao{Assunto: OperacaoPrazos, Pessoa: "Ana", Ate: m.dia(2)})
	dia := func(n int) string { return m.meiaNoite(n).Format(formatoDia) }
	if got := quandos(v.Partes[0]); !slices.Equal(got, []string{dia(2), dia(-1)}) {
		t.Errorf("prazos = %v", got)
	}
	conferirNomes(t, "tarefas", v.Partes[1].Itens, "Véspera", "Vencida")
	if v.Partes[2].Total != 1 || !strings.Contains(v.Janela, "com o que já venceu") {
		t.Errorf("audiências = %+v, janela = %q", v.Partes[2], v.Janela)
	}
	tudo := m.verPedido(t, "admin", PedidoDaOperacao{Assunto: OperacaoPrazos})
	if a, b, c := tudo.Partes[0].Total, tudo.Partes[1].Total, tudo.Partes[2].Total; a != 6 || b != 7 || c != 4 {
		t.Errorf("sem período = %d, %d e %d", a, b, c)
	}
	passado := m.verPedido(t, "admin", PedidoDaOperacao{Assunto: OperacaoPrazos, Pessoa: "Beto", De: m.dia(-9), Ate: m.dia(-8)})
	if passado.Vazio != "Nenhum prazo de processo, tarefa, audiência, reunião nem retorno a cliente neste período." {
		t.Errorf("sem nada = %+v", passado)
	}
}

// Tarefa de colega só a administração vê: a visão avisa, e pedindo a de um colega a parte das tarefas não sai.
func TestOperacao_PrazosParaOAtendente(t *testing.T) {
	m := montarPrazos(t)
	periodo := PedidoDaOperacao{Assunto: OperacaoPrazos, De: m.dia(3), Ate: m.dia(5)}
	todos := m.verPedido(t, "beto", periodo)
	conferirNomes(t, "tarefas do Beto", todos.parte(t, "tarefas com prazo").Itens, "De quem saiu", "Do Beto")
	if todos.parte(t, "prazos de processo").Total != 3 || !strings.Contains(todos.Visao, "menos as tarefas e a agenda dos colegas") {
		t.Errorf("escritório para o atendente = %+v", todos)
	}
	periodo.Pessoa = "eu"
	if v := m.verPedido(t, "ana", periodo); v.parte(t, "tarefas com prazo").Total != 2 || strings.Contains(v.Visao, "colegas") {
		t.Errorf("as próprias = %+v", v)
	}
	periodo.Pessoa = "ana"
	if v := m.verPedido(t, "beto", periodo); len(v.Partes) != 2 || v.parte(t, "audiências").Total != 2 || !strings.Contains(v.Visao, "menos as tarefas e a agenda dos colegas") {
		t.Errorf("as da colega = %+v", v)
	}
	periodo.Parte = "tarefas com prazo"
	m.recusa(t, "beto", periodo, "só a administração vê")
	if v := m.verPedido(t, "ana", PedidoDaOperacao{Assunto: OperacaoPrazos, Pessoa: "beto", De: m.dia(8), Ate: m.dia(9)}); v.Vazio != "Nenhum prazo de processo nem audiência neste período." {
		t.Errorf("o vazio fala das tarefas do colega, que não foram lidas: %+v", v)
	}
}

func TestOperacao_AudienciasNoPeriodo(t *testing.T) {
	m := montarPrazos(t)
	v := m.verPedido(t, "beto", PedidoDaOperacao{Assunto: OperacaoAudiencias, Pessoa: "ana", De: m.dia(3), Ate: m.dia(5)})
	if p := v.parte(t, "próximas audiências"); p.Total != 2 || !strings.Contains(p.Regra, "os dois dias incluídos") || v.Janela == "" {
		t.Errorf("da Ana = %+v", v)
	}
	if v = m.verPedido(t, "beto", PedidoDaOperacao{Assunto: OperacaoAudiencias, Pessoa: "beto", De: m.dia(3)}); v.Vazio != "Nenhuma audiência agendada neste período, de agora em diante." {
		t.Errorf("do Beto = %+v", v)
	}
}

func TestOperacao_PeriodoRecusado(t *testing.T) {
	m := novaMesaOperacao(t)
	m.recusa(t, "ana", PedidoDaOperacao{Assunto: OperacaoPrazos, De: "04/01/2027"}, "AAAA-MM-DD")
	m.recusa(t, "ana", PedidoDaOperacao{Assunto: OperacaoPrazos, Ate: "2027-02-30"}, "AAAA-MM-DD")
	m.recusa(t, "ana", PedidoDaOperacao{Assunto: OperacaoAudiencias, De: "2027-01-05", Ate: "2027-01-04"}, "Período invertido")
	for assunto := range leituras {
		if assunto != OperacaoPrazos && assunto != OperacaoAudiencias {
			m.recusa(t, "admin", PedidoDaOperacao{Assunto: assunto, De: "2027-01-04"}, "só valem nos assuntos prazos e audiencias")
		}
	}
	m.recusa(t, "admin", PedidoDaOperacao{Assunto: OperacaoResponsavel, Termo: "Maria", Ate: "2027-01-04"}, "só valem")
	m.recusa(t, "ana", PedidoDaOperacao{Assunto: OperacaoPrazos, APartirDe: -1}, "a partir de 1")
}

// Spec 116, item 3: a lista cortada continua em todo assunto, na mesma ordem, mesmo com 70 itens de nome igual.
func TestOperacao_ListaEmPaginas(t *testing.T) {
	m := novaMesaOperacao(t)
	pasta := m.pasta(t, m.a, "Homônimo", nil, nil, false)
	for i := range 70 {
		m.pendenciaDe(t, m.a, pasta, "outro", fmt.Sprintf("Pendência %02d", i), 3, false) // mesma data e mesmo link
		if i > 0 {
			m.pasta(t, m.a, "Homônimo", nil, nil, false)
		}
	}
	for _, p := range []PedidoDaOperacao{{Assunto: OperacaoPendencias}, {Assunto: OperacaoCarteira, Parte: "  CLIENTES "}} {
		vistos := map[string]bool{}
		var tamanhos []int
		for p.APartirDe = 1; p.APartirDe > 0; {
			v := m.verPedido(t, "admin", p)
			if len(v.Partes) != 1 || v.Partes[0].Total != 70 || len(v.Partes[0].Itens) == 0 {
				t.Fatalf("%+v = %+v", p, v)
			}
			for _, it := range v.Partes[0].Itens {
				vistos[it.Nome+it.Link] = true
			}
			tamanhos = append(tamanhos, len(v.Partes[0].Itens))
			if fora := v.Partes[0].ForaDaLista; fora != 70-len(vistos) {
				t.Errorf("%+v: fora da lista = %d, vistos = %d", p, fora, len(vistos))
			}
			p.APartirDe = v.Partes[0].ContinuaEm
		}
		if len(vistos) != 70 || !slices.Equal(tamanhos, []int{30, 30, 10}) {
			t.Errorf("%s: %d diferentes em %v", p.Assunto, len(vistos), tamanhos)
		}
	}
}

func TestOperacao_ParteEPosicaoRecusadas(t *testing.T) {
	m := montarCarteira(t)
	m.recusa(t, "admin", PedidoDaOperacao{Assunto: OperacaoCarteira, APartirDe: 11}, "clientes, processos ativos, tarefas abertas")
	m.recusa(t, "admin", PedidoDaOperacao{Assunto: OperacaoCarteira, Parte: "lucros"}, "clientes, processos ativos, tarefas abertas")
	m.recusa(t, "admin", PedidoDaOperacao{Assunto: OperacaoResponsavel, Termo: "Cliente", Parte: "lucros"}, "pastas, processos, tarefas abertas, tarefas concluídas")
	if v := m.verPedido(t, "admin", PedidoDaOperacao{Assunto: OperacaoCarteira, Parte: "clientes", APartirDe: 11}); len(v.Partes[0].Itens) != 2 || v.Partes[0].ContinuaEm != 0 {
		t.Errorf("fim da carteira = %+v", v)
	}
	if v := m.verPedido(t, "admin", PedidoDaOperacao{Assunto: OperacaoHoje, Pessoa: "todos", Parte: "reunioes de hoje"}); len(v.Partes) != 1 || !strings.HasPrefix(v.Vazio, "Nada nesta parte") {
		t.Errorf("parte sem nada = %+v", v)
	}
	if v := m.verPedido(t, "admin", PedidoDaOperacao{Assunto: OperacaoResponsavel, Termo: "Zuleica", Parte: "tarefas abertas"}); !strings.HasPrefix(v.Vazio, "Nada nesta parte") {
		t.Errorf("o termo está noutra parte = %+v", v)
	}
}

// Spec 117: o período que para na sexta avisa do prazo do sábado, só o da pessoa; até o domingo ele já está no total.
func TestOperacao_PrazoNoFimDeSemanaDepois(t *testing.T) {
	m := novaMesaOperacao(t)
	sabado := 1
	for m.meiaNoite(sabado).Weekday() != time.Saturday {
		sabado++
	}
	contato := inserir(t, m.pool, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, 'Cliente Um') RETURNING id`, m.a)
	pasta := m.pasta(t, m.a, "Cliente Um", m.sessoes["ana"].UsuarioID, nil, false)
	inserir(t, m.pool, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`, m.a, pasta, contato)
	m.processo(t, m.a, "11111111120268260100", contato, 1, sabado)
	for _, c := range []struct {
		pessoa string
		ate    int
		avisa  bool
		total  int
	}{{"Ana", sabado - 1, true, 0}, {"Beto", sabado - 1, false, 0}, {"Ana", sabado + 1, false, 1}} {
		v := m.verPedido(t, "admin", PedidoDaOperacao{Assunto: OperacaoPrazos, Pessoa: c.pessoa, De: m.dia(0), Ate: m.dia(c.ate)})
		if avisou := strings.Contains(v.Janela, "vencem mais 1 prazos"); avisou != c.avisa || v.Partes[0].Total != c.total {
			t.Errorf("%+v: janela %q, total %d", c, v.Janela, v.Partes[0].Total)
		}
	}
}
