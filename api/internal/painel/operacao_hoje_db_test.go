package painel

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// montarHoje dá à Ana um item de cada parte de hoje e ao Beto uma tarefa.
func montarHoje(t *testing.T) *mesaOperacao {
	t.Helper()
	m := novaMesaOperacao(t)
	ana := m.sessoes["ana"].UsuarioID
	contato := inserir(t, m.pool, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, 'Cliente Um') RETURNING id`, m.a)
	pasta := m.pasta(t, m.a, "Cliente Um", ana, nil, false)
	inserir(t, m.pool, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`, m.a, pasta, contato)
	m.itemBarema(t, m.a, pasta, "RG", 1, "pendente")
	proc := m.processo(t, m.a, "11111111120268260100", contato, 1, 0)
	m.processo(t, m.a, "22222222220268260100", contato, 1, 1) // amanhã: não é de hoje
	m.audiencia(t, pasta, proc, m.agora.Add(3*time.Hour), nil)
	m.audiencia(t, pasta, proc, m.agora.AddDate(0, 0, 1), nil)
	m.tarefaAberta(t, m.a, "Vencida", ana, nil, m.agora.AddDate(0, 0, -2), "pendente")
	m.tarefaAberta(t, m.a, "Vence às 18h", ana, nil, m.agora.Add(6*time.Hour), "pendente")
	m.tarefaAberta(t, m.a, "Amanhã", ana, nil, m.agora.AddDate(0, 0, 1), "pendente")
	m.tarefaAberta(t, m.a, "Do Beto", m.sessoes["beto"].UsuarioID, nil, m.agora.Add(time.Hour), "pendente")
	inserir(t, m.pool, `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, tipo, inicio, duracao_min)
		VALUES ($1, 'Reunião interna', 'pessoa', $2, 'reuniao', $3, 30) RETURNING id`, m.a, ana, m.agora.Add(time.Hour))
	m.op.Reunioes = func(context.Context, pgtype.UUID, time.Time, time.Time) ([]agenda.ReuniaoMarcada, error) {
		return []agenda.ReuniaoMarcada{{ConversaID: idN(1), Inicio: m.agora.Add(2 * time.Hour), Cliente: "Cliente Dois", Responsavel: ana}}, nil
	}
	m.op.Retornos = func(context.Context, pgtype.UUID, time.Time) ([]conversa.Espera, error) {
		return []conversa.Espera{{ConversaID: idN(2), Contato: "Cliente Três", Quando: m.agora.Add(-time.Hour), Responsavel: ana}, {ConversaID: idN(3), Contato: "Sem dono", Quando: m.agora}}, nil
	}
	return m
}

// Pergunta 5: o dia de quem pergunta, com o que já venceu; a direção pede de todos.
func TestOperacao_Hoje(t *testing.T) {
	m := montarHoje(t)
	totais := func(v Operacao) (out []int) {
		for _, p := range v.Partes {
			out = append(out, p.Total)
		}
		return out
	}
	v := m.ver(t, "ana", OperacaoHoje, "", "")
	if got := totais(v); !slices.Equal(got, []int{1, 1, 2, 2, 1}) {
		t.Errorf("Ana = %v: %+v", got, v)
	}
	if p := v.parte(t, "retornos a clientes"); p.SemResponsavel != 1 || p.Itens[0].Motivos[0] != "retorno prometido e ainda não feito" {
		t.Errorf("retornos = %+v", p)
	}
	conferirNomes(t, "tarefas", v.parte(t, "tarefas").Itens, "Vencida", "Vence às 18h")
	conferirNomes(t, "reuniões", v.parte(t, "reuniões de hoje").Itens, "Reunião interna", "Reunião com Cliente Dois")
	if got := totais(m.ver(t, "admin", OperacaoHoje, "todos", "")); !slices.Equal(got, []int{1, 1, 3, 2, 2}) {
		t.Errorf("todos = %v", got)
	}
}

// Pergunta 6: cada risco com a prova; o atendente não recebe a carga nem a tarefa de colega.
func TestOperacao_Riscos(t *testing.T) {
	m := montarHoje(t)
	m.processo(t, m.a, "33333333320268260100", nil, 60, -1)
	m.conversa(t, m.a, "Sem resposta", "entrada", m.agora.AddDate(0, 0, -20), false)
	for range 12 {
		m.tarefaAberta(t, m.a, "Carga", m.sessoes["beto"].UsuarioID, nil, nil, "pendente")
	}
	v := m.ver(t, "admin", OperacaoRiscos, "", "")
	for nome, esperado := range map[string]int{"prazo fatal sem responsável": 1, "prazo vencido": 2, "carga muito acima das outras pessoas": 1,
		"cliente sem resposta": 1, "processo parado": 1, "pasta sem documento perto de audiência": 2} {
		if p := v.parte(t, nome); p.Total != esperado || p.Regra == "" || p.Itens[0].Link == "" || len(p.Itens[0].Motivos) == 0 {
			t.Errorf("%s = %+v", nome, p)
		}
	}
	v = m.ver(t, "beto", OperacaoRiscos, "", "")
	if slices.ContainsFunc(v.Partes, func(p ParteDaOperacao) bool { return strings.HasPrefix(p.Nome, "carga") }) {
		t.Error("atendente recebeu a carga da equipe")
	}
	if p := v.parte(t, "prazo vencido"); p.Total != 1 || !strings.Contains(v.Visao, "menos as tarefas dos colegas") {
		t.Errorf("atendente: %+v, visão %q", p, v.Visao)
	}
}

// Espaço privado: quem não tem acesso não lê o título em lugar nenhum e não acha a tarefa pelo termo.
func TestOperacao_EspacoPrivado(t *testing.T) {
	p := novaMesaPrivada(t)
	m := novaMesaOperacao(t)
	m.mesaLembretes, m.a, m.agora = p.mesaLembretes, p.sessoes["admin"].TenantID, time.Now()
	if _, err := m.pool.Exec(t.Context(), `UPDATE tarefas SET prioridade = 'urgente', criada_em = now() - interval '30 days' WHERE tenant_id = $1`, m.a); err != nil {
		t.Fatal(err)
	}
	for assunto, parte := range map[string]string{OperacaoPrioritarias: "tarefas prioritárias", OperacaoParadas: "tarefas paradas"} {
		r := m.ver(t, "responsavel", assunto, "", "").parte(t, parte)
		if r.Total != 3 || !slices.ContainsFunc(r.Itens, func(it ItemOperacao) bool { return it.Nome == tituloQueroOculto && it.Cliente == "" && it.Tempo != "" }) {
			t.Errorf("%s do responsável sem acesso = %+v", assunto, r)
		}
		if r = m.ver(t, "responsavel", assunto, "", "acesso gestor").parte(t, parte); r.Total != 0 {
			t.Errorf("%s: o aviso no lugar do título casou com o termo: %+v", assunto, r)
		}
	}
	inserir(t, m.pool, `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, lista_id, cliente_id, status, concluida_em)
		SELECT tenant_id, descricao, origem, responsavel_id, lista_id, cliente_id, 'concluida', now() FROM tarefas WHERE id = $1 RETURNING id`, p.privada)
	for _, quem := range []string{"responsavel", "fora"} {
		if r := m.ver(t, quem, OperacaoResponsavel, "", "sigilo titulo").parte(t, "tarefas concluídas"); r.Total != 0 {
			t.Errorf("%s achou a concluída de espaço privado: %+v", quem, r)
		}
		for _, pedido := range []PedidoDaOperacao{{Assunto: OperacaoAtrasadas}, {Assunto: OperacaoPrioritarias}, {Assunto: OperacaoParadas}, {Assunto: OperacaoHoje}, {Assunto: OperacaoRiscos}, {Assunto: OperacaoPrazos}, {Assunto: OperacaoResponsavel, Termo: "sigilo titulo"}} {
			v := m.ver(t, quem, pedido.Assunto, pedido.Pessoa, pedido.Termo)
			for _, parte := range v.Partes {
				for _, it := range parte.Itens {
					if strings.Contains(it.Nome+it.Cliente, "SIGILO") && parte.Nome != "pastas" {
						t.Errorf("%s/%s leu %+v", quem, pedido.Assunto, it)
					}
				}
			}
		}
	}
	if r := m.ver(t, "membro", OperacaoResponsavel, "", "sigilo titulo").parte(t, "tarefas abertas"); r.Total == 0 {
		t.Error("o membro do espaço não achou a tarefa")
	}
	for _, quem := range []string{"membro", "gestor", "admin"} {
		if r := m.ver(t, quem, OperacaoResponsavel, "", "sigilo titulo").parte(t, "tarefas concluídas"); r.Total != 1 {
			t.Errorf("%s vê o espaço e não achou a concluída: %+v", quem, r)
		}
	}
}

// Spec 115, seção C: a tarefa já feita aparece como concluída, a mais nova primeiro, com quem concluiu ou respondia e quando.
func TestOperacao_Concluidas(t *testing.T) {
	m := novaMesaOperacao(t)
	ana, beto := m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	ivo := m.pasta(t, m.a, "Ivo Fictício", nil, nil, false)
	concluir := func(tenant pgtype.UUID, desc string, resp, por, cliente any, em time.Time) pgtype.UUID {
		return inserir(t, m.pool, `UPDATE tarefas SET concluida_em = $2, concluida_por = $3 WHERE id = $1 RETURNING id`,
			m.tarefaAberta(t, tenant, desc, resp, cliente, nil, "concluida"), em, por)
	}
	for i := range 9 {
		concluir(m.a, "Minuta de acordo antiga", ana, beto, ivo, m.agora.AddDate(0, 0, -i-10))
	}
	concluir(m.a, "Minuta de acordo sem ninguém", nil, nil, ivo, m.agora.AddDate(0, 0, -4))
	importada := concluir(m.a, "Minuta de acordo importada", m.inativo, nil, ivo, m.agora.AddDate(0, 0, -3))
	inserir(t, m.pool, `UPDATE tarefas SET arquivada_em = now() WHERE id = $1 RETURNING id`, importada)
	nova := concluir(m.a, "Minuta de acordo do Ivo", ana, beto, nil, m.agora.AddDate(0, 0, -2))
	concluir(m.a, "Minuta de acordo", ana, beto, nil, m.agora)
	concluir(m.sessoes["outro"].TenantID, "Minuta de acordo do Ivo", nil, nil, nil, m.agora)
	v := m.ver(t, "beto", OperacaoResponsavel, "", "minuta acordo ivo")
	p := v.parte(t, "tarefas concluídas")
	if p.Total != 12 || len(p.Itens) != maxItensPorParte || p.ForaDaLista != 2 || v.Vazio != "" || v.parte(t, "tarefas abertas").Total != 0 {
		t.Fatalf("concluídas = %+v", p)
	}
	if it := p.Itens[0]; it.Nome != "Minuta de acordo do Ivo" || !slices.Equal(it.Motivos, []string{"concluída por Beto"}) || it.Responsavel != "Ana" ||
		it.Quando != m.agora.AddDate(0, 0, -2).Format(formatoHora) || it.Tempo != "há 2 dias" || it.Link != "/tarefas?aberto="+nova.String() {
		t.Errorf("a mais nova = %+v", it)
	}
	if it := p.Itens[1]; it.Cliente != "Ivo Fictício" || it.Motivos[0] != "concluída, sem registro de quem foi; respondia por ela: Saiu" || it.Responsavel != ninguemDefinido {
		t.Errorf("a importada, de quem já saiu = %+v", it)
	}
	if it := p.Itens[2]; it.Motivos[0] != "concluída, sem registro de quem foi" {
		t.Errorf("a sem ninguém = %+v", it)
	}
}

// Regra 10: a leitura que falha é dita e as outras aparecem; sem nada, diz que não há nada pendente.
func TestOperacao_FalhaENadaPendente(t *testing.T) {
	m := novaMesaOperacao(t)
	for _, assunto := range []string{OperacaoAguardando, OperacaoAtrasadas, OperacaoProcessos, OperacaoHoje, OperacaoRiscos, OperacaoPendencias, OperacaoDocumentos} {
		if v := m.ver(t, "admin", assunto, "", ""); v.Vazio != "Nada pendente." || len(v.NaoResponderam) != 0 || v.LidoEm != m.agora.Format(formatoHora) {
			t.Errorf("%s vazio = %+v", assunto, v)
		}
	}
	m.conversa(t, m.a, "Na fila", "entrada", m.agora.Add(-time.Hour), true)
	m.falha = errors.New("banco fora")
	v := m.ver(t, "ana", OperacaoAguardando, "", "")
	p := v.parte(t, "clientes aguardando atendimento")
	if !slices.Equal(v.NaoResponderam, []string{leituraConsultas}) || v.Vazio != "" || p.Total != 1 || !p.Incompleta {
		t.Errorf("com falha = %+v", v)
	}
}

// O vazio só vale até o dia lido: o assunto que lê prazo e audiência diz até que dia leu cada um e qual é o próximo prazo.
func TestOperacao_DizAteQueDiaLeu(t *testing.T) {
	m := novaMesaOperacao(t)
	m.processo(t, m.a, "11111111120268260100", nil, 1, 3)
	for assunto, ate := range map[string][2]int{OperacaoProcessos: {1, 7}, OperacaoRiscos: {1, 7}, OperacaoHoje: {0, 0}} {
		v := m.ver(t, "admin", assunto, "", "")
		for i, nome := range []string{"processo", "audiência"} {
			if quero := nome + " só até " + m.agora.AddDate(0, 0, ate[i]).Format(formatoDia); !strings.Contains(v.Janela, quero) {
				t.Errorf("%s: janela = %q, quero %q", assunto, v.Janela, quero)
			}
		}
		if quero := "vence em " + m.agora.AddDate(0, 0, 3).Format(formatoDia) + " (em 3 dias), no processo 1111111"; !strings.Contains(v.Janela, quero) {
			t.Errorf("%s: janela = %q, quero %q", assunto, v.Janela, quero)
		}
	}
}

// Spec 116, item 32: com período pedido vêm também a tarefa marcada na agenda, a reunião e o retorno daqueles dias, com a visão do "hoje".
func TestOperacao_AgendaDoPeriodo(t *testing.T) {
	m := novaMesaOperacao(t)
	ana, beto := m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	evento := func(desc, tipo string, dono pgtype.UUID, inicio time.Time, prazo any) {
		inserir(t, m.pool, `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, tipo, inicio, prazo) VALUES ($1, $2, 'pessoa', $3, $4, $5, $6) RETURNING id`,
			m.a, desc, dono, tipo, inicio, prazo)
	}
	evento("Interna de hoje", "reuniao", ana, m.agora.Add(time.Hour), nil)
	evento("Vistoria de hoje", "compromisso", ana, m.agora.Add(time.Hour), nil)
	evento("Interna", "reuniao", ana, m.meiaNoite(1), nil)
	evento("Vistoria", "compromisso", ana, m.meiaNoite(2).Add(-time.Minute), nil)
	evento("Com prazo e na agenda", "tarefa", ana, m.meiaNoite(1).Add(9*time.Hour), m.meiaNoite(1).Add(15*time.Hour))
	evento("Vistoria do Beto", "compromisso", beto, m.meiaNoite(1).Add(time.Hour), nil)
	evento("Vistoria do dia seguinte", "compromisso", ana, m.meiaNoite(2), nil)
	m.op.Reunioes = func(_ context.Context, _ pgtype.UUID, de, ate time.Time) (out []agenda.ReuniaoMarcada, _ error) {
		for i, em := range []time.Time{m.agora.Add(2 * time.Hour), m.meiaNoite(1).Add(10 * time.Hour), m.meiaNoite(2)} {
			if !em.Before(de) && em.Before(ate) {
				out = append(out, agenda.ReuniaoMarcada{ConversaID: idN(byte(i)), Inicio: em, Cliente: "Cliente Dois", Responsavel: ana})
			}
		}
		return out, nil
	}
	m.op.Retornos = func(_ context.Context, _ pgtype.UUID, ate time.Time) (out []conversa.Espera, _ error) {
		for i, em := range []time.Time{m.agora.Add(-time.Hour), m.meiaNoite(1).Add(11 * time.Hour), m.meiaNoite(2)} {
			if em.Before(ate) {
				out = append(out, conversa.Espera{ConversaID: idN(byte(i)), Contato: "Cliente Três", Quando: em, Responsavel: ana})
			}
		}
		return out, nil
	}
	amanha := PedidoDaOperacao{Assunto: OperacaoPrazos, Pessoa: "eu", De: m.dia(1), Ate: m.dia(1)}
	dia := m.meiaNoite(1).Format(formatoDia)
	conferir := func(quem string, v Operacao, vistorias, reunioes, retornos []string) {
		t.Helper()
		conferirNomes(t, quem+", agenda", v.parte(t, "tarefas na agenda").Itens, vistorias...)
		conferirNomes(t, quem+", reuniões", v.parte(t, "reuniões").Itens, reunioes...)
		if got := quandos(v.parte(t, "retornos a clientes")); !slices.Equal(got, retornos) {
			t.Errorf("%s, retornos = %v, quer %v", quem, got, retornos)
		}
	}
	v := m.verPedido(t, "ana", amanha)
	conferir("Ana", v, []string{"Vistoria"}, []string{"Interna", "Reunião com Cliente Dois"}, []string{dia + " 11:00"})
	conferirNomes(t, "pelo prazo", v.parte(t, "tarefas com prazo").Itens, "Com prazo e na agenda")
	if it := v.parte(t, "reuniões").Itens[1]; it.Quando != dia+" 10:00" || it.Motivos[0] != "reunião em "+dia {
		t.Errorf("reunião de amanhã = %+v", it)
	}
	if it := v.parte(t, "retornos a clientes").Itens[0]; it.Motivos[0] != "retorno a fazer em "+dia {
		t.Errorf("o dia do retorno parece o da promessa: %+v", it)
	}
	amanha.Pessoa = ""
	conferir("escritório para a direção", m.verPedido(t, "admin", amanha), []string{"Vistoria do Beto", "Vistoria"}, []string{"Interna", "Reunião com Cliente Dois"}, []string{dia + " 11:00"})
	v = m.verPedido(t, "beto", amanha)
	conferir("escritório para o Beto", v, []string{"Vistoria do Beto"}, nil, []string{})
	if !strings.HasPrefix(v.parte(t, "reuniões").Regra, "só as de quem perguntou") || !strings.Contains(v.Visao, "a agenda dos colegas") {
		t.Errorf("o atendente não soube que a agenda é só a dele: %+v", v)
	}
	amanha.Pessoa = "ana"
	if v = m.verPedido(t, "beto", amanha); len(v.Partes) != 2 {
		t.Errorf("a agenda da colega saiu: %+v", v.Partes)
	}
	amanha.Pessoa, amanha.De = "eu", ""
	hoje := m.agora.In(fusoSP).Add(-time.Hour).Format(formatoHora)
	conferir("até amanhã", m.verPedido(t, "ana", amanha), []string{"Vistoria de hoje", "Vistoria"},
		[]string{"Interna de hoje", "Reunião com Cliente Dois", "Interna", "Reunião com Cliente Dois"}, []string{hoje, dia + " 11:00"})
	m.op.Reunioes = func(context.Context, pgtype.UUID, time.Time, time.Time) ([]agenda.ReuniaoMarcada, error) {
		return make([]agenda.ReuniaoMarcada, agenda.MaxReunioesDoPeriodo), nil
	}
	amanha.De, amanha.Ate = m.dia(1), ""
	if v = m.verPedido(t, "ana", amanha); !v.parte(t, "reuniões").Incompleta || !slices.Contains(v.NaoResponderam, reunioesCortadas) {
		t.Errorf("o corte das reuniões não foi dito: %+v", v)
	}
	if v = m.ver(t, "ana", OperacaoPrazos, "", ""); len(v.Partes) != 3 {
		t.Errorf("sem período mudou: %+v", v.Partes)
	}
}
