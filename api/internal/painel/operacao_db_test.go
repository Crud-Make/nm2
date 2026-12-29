package painel

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agenda"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// mesaOperacao põe o relógio ao meio-dia de hoje, porque a leitura de processos usa o dia do sistema.
type mesaOperacao struct {
	mesaLembretes
	op        *Operador
	agora     time.Time
	a         pgtype.UUID
	consultas []conversa.Espera
	falha     error
}

func novaMesaOperacao(t *testing.T) *mesaOperacao {
	t.Helper()
	m := &mesaOperacao{mesaLembretes: novaMesaLembretes(t), agora: instanteSP(time.Now().In(fusoSP)).Add(12 * time.Hour)}
	m.a = m.sessoes["admin"].TenantID
	m.op = &Operador{Banco: m.pool, Equipe: usuario.New(m.pool).Equipe,
		Reunioes: func(context.Context, pgtype.UUID, time.Time, time.Time) ([]agenda.ReuniaoMarcada, error) {
			return nil, nil
		},
		Consultas: func(context.Context, pgtype.UUID) ([]conversa.Espera, error) { return m.consultas, m.falha },
		Retornos:  func(context.Context, pgtype.UUID, time.Time) ([]conversa.Espera, error) { return nil, nil }}
	return m
}

func (m *mesaOperacao) ver(t *testing.T, quem, assunto, pessoa, termo string) Operacao {
	t.Helper()
	v, err := m.op.Ver(t.Context(), m.sessoes[quem], m.agora, PedidoDaOperacao{assunto, pessoa, termo})
	if err != nil {
		t.Fatalf("%s/%s: %v", quem, assunto, err)
	}
	return v
}

func (v Operacao) parte(t *testing.T, nome string) ParteDaOperacao {
	t.Helper()
	for _, p := range v.Partes {
		if p.Nome == nome {
			return p
		}
	}
	t.Fatalf("sem a parte %q em %+v", nome, v)
	return ParteDaOperacao{}
}

// conversa cria uma conversa com a última mensagem na direção dada; na fila, espera desde o mesmo instante.
func (m *mesaOperacao) conversa(t *testing.T, tenant pgtype.UUID, nome, direcao string, em time.Time, fila bool) pgtype.UUID {
	t.Helper()
	ct := inserir(t, m.pool, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, $2) RETURNING id`, tenant, nome)
	id := inserir(t, m.pool, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, atendimento, motivo, aguardando_desde, previa)
		VALUES ($1, $2, 'whatsapp', $3, CASE WHEN $4 THEN 'aguardando_humano' ELSE 'ia' END, CASE WHEN $4 THEN 'pediu_humano' END,
		CASE WHEN $4 THEN $3::timestamptz END, 'TEXTO-DO-CLIENTE') RETURNING id`, tenant, ct, em, fila)
	inserir(t, m.pool, `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		VALUES ($1, $2, 'whatsapp', uuidv7()::text, $3, 'text', '{}', CASE WHEN $3 = 'entrada' THEN 'recebida' ELSE 'enviada' END, $4) RETURNING id`, tenant, id, direcao, em)
	return id
}

// processo cria um processo ativo com a última movimentação há tantos dias e, se prazo não for nulo, um prazo aberto.
func (m *mesaOperacao) processo(t *testing.T, tenant pgtype.UUID, cnj string, contato any, dias int, prazo any) pgtype.UUID {
	t.Helper()
	id := inserir(t, m.pool, `INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por) VALUES ($1, $2, $3,
		CASE WHEN $3::uuid IS NULL THEN 'ninguem' ELSE 'equipe' END) RETURNING id`, tenant, cnj, contato)
	mov := inserir(t, m.pool, `INSERT INTO movimentacoes (tenant_id, processo_id, origem, recebido_em, data_movimento, texto, criado_por)
		VALUES ($1, $2, 'manual', now(), ($3::timestamptz AT TIME ZONE 'America/Sao_Paulo')::date - $4::int, 'x', (SELECT id FROM usuarios WHERE tenant_id = $1 LIMIT 1)) RETURNING id`,
		tenant, id, m.agora, dias)
	if prazo != nil {
		inserir(t, m.pool, `INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite)
			VALUES ($1, $2, 5, false, ($3::timestamptz AT TIME ZONE 'America/Sao_Paulo')::date + $4::int) RETURNING id`, tenant, mov, m.agora, prazo)
	}
	return id
}

func (m *mesaOperacao) audiencia(t *testing.T, cliente, processo pgtype.UUID, em time.Time, advogado any) {
	t.Helper()
	inserir(t, m.pool, `INSERT INTO audiencias (tenant_id, cliente_id, processo_id, tipo, data_hora, advogado_id, criado_por)
		VALUES ($1, $2, $3, 'una', $4, $5, $6) RETURNING id`, m.a, cliente, processo, em, advogado, m.sessoes["admin"].UsuarioID)
}

// Pergunta 1: fila, sem resposta e consulta na mesma lista, cada conversa uma vez, com o número da caixa e o corte dito.
func TestOperacao_Aguardando(t *testing.T) {
	m := novaMesaOperacao(t)
	for i := range 33 {
		m.conversa(t, m.a, fmt.Sprintf("Fila %02d", i), "entrada", m.agora.Add(-time.Duration(i+1)*time.Hour), true)
	}
	antiga := m.conversa(t, m.a, "Mais antiga", "entrada", m.agora.AddDate(0, 0, -5), false)
	m.conversa(t, m.a, "Já respondida", "saida", m.agora.AddDate(0, 0, -9), false)
	m.conversa(t, m.sessoes["outro"].TenantID, "Outro escritório", "entrada", m.agora.AddDate(0, 0, -9), true)
	m.consultas = []conversa.Espera{{ConversaID: antiga, Contato: "Mais antiga", Quando: m.agora.AddDate(0, 0, -2)}}
	p := m.ver(t, "ana", OperacaoAguardando, "", "").parte(t, "clientes aguardando atendimento")
	if p.Total != 34 || len(p.Itens) != maxItensOperacao || p.ForaDaLista != 4 {
		t.Fatalf("total = %d, itens = %d, fora = %d", p.Total, len(p.Itens), p.ForaDaLista)
	}
	if it := p.Itens[0]; it.Nome != "Mais antiga" || len(it.Motivos) != 2 || it.Tempo != "há 5 dias" || it.Responsavel != ninguemDefinido {
		t.Errorf("primeiro = %+v", it)
	}
	c, err := conversa.ContarConversas(t.Context(), m.pool, m.a, conversa.Filtro{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(p.PorMotivo, TotalPorNome{"passada para a equipe e ninguém assumiu", int(c.Fila)}) {
		t.Errorf("fila da caixa = %d, por motivo = %+v", c.Fila, p.PorMotivo)
	}
	if strings.Contains(fmt.Sprintf("%+v", p), "TEXTO-DO-CLIENTE") {
		t.Error("o texto da mensagem voltou")
	}
}

// Pergunta 2: o total é o da semana (tela) com mais itens que o corte; atendente não vê colega; admin vê por pessoa.
func TestOperacao_Atrasadas(t *testing.T) {
	m := novaMesaOperacao(t)
	ana, beto := m.sessoes["ana"], m.sessoes["beto"]
	for i := range 35 {
		m.tarefaAberta(t, m.a, fmt.Sprintf("Tarefa %02d", i), ana.UsuarioID, nil, m.agora.AddDate(0, 0, -i-1), "pendente")
	}
	m.tarefaAberta(t, m.a, "Só do Beto", beto.UsuarioID, nil, m.agora.Add(-time.Minute), "pendente")
	m.tarefaAberta(t, m.a, "Concluída", ana.UsuarioID, nil, m.agora.AddDate(0, 0, -3), "concluida")
	m.tarefaAberta(t, m.a, "Futura", ana.UsuarioID, nil, m.agora.Add(time.Minute), "pendente")
	s, err := VerSemana(t.Context(), m.pool, ana, m.agora)
	if err != nil {
		t.Fatal(err)
	}
	v := m.ver(t, "ana", OperacaoAtrasadas, "todos", "")
	p := v.parte(t, "tarefas atrasadas")
	if int64(p.Total) != int64(s.Fazer.Atrasadas) || p.Total != 35 || len(p.Itens) != 30 || p.ForaDaLista != 5 {
		t.Errorf("total = %d, tela = %d, itens = %d, fora = %d", p.Total, s.Fazer.Atrasadas, len(p.Itens), p.ForaDaLista)
	}
	if p.Itens[0].Tempo != "35 dias de atraso" || v.Visao != "só o que é de quem perguntou" {
		t.Errorf("primeiro = %+v, visão = %q", p.Itens[0], v.Visao)
	}
	var recusa RecusaDaOperacao
	if _, err := m.op.Ver(t.Context(), ana, m.agora, PedidoDaOperacao{OperacaoAtrasadas, "beto", ""}); !errors.As(err, &recusa) {
		t.Errorf("colega: err = %v", err)
	}
	p = m.ver(t, "admin", OperacaoAtrasadas, "", "").parte(t, "tarefas atrasadas")
	if p.Total != 36 || !slices.Equal(p.PorPessoa, []TotalPorNome{{"Ana", 35}, {"Beto", 1}}) {
		t.Errorf("admin: total = %d, por pessoa = %+v", p.Total, p.PorPessoa)
	}
	if p = m.ver(t, "admin", OperacaoAtrasadas, "BETO", "").parte(t, "tarefas atrasadas"); p.Total != 1 || p.Itens[0].Tempo != "venceu hoje" {
		t.Errorf("admin, beto = %+v", p)
	}
	if v = m.ver(t, "outro", OperacaoAtrasadas, "", ""); v.Vazio != "Nada pendente." {
		t.Errorf("outro escritório = %+v", v)
	}
}

func TestOperacao_PessoaAmbigua(t *testing.T) {
	m := novaMesaOperacao(t)
	inserir(t, m.pool, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) VALUES ($1, uuidv7()::text || '@teste.local', 'Ana Souza', 'atendente', 'x') RETURNING id`, m.a)
	for nome, esperado := range map[string]string{"ana": "Ana, Ana Souza", "zeca": "A equipe é: Ana, Ana Souza, Beto, Rita Admin"} {
		_, err := m.op.Ver(t.Context(), m.sessoes["admin"], m.agora, PedidoDaOperacao{OperacaoHoje, nome, ""})
		if err == nil || !strings.Contains(err.Error(), esperado) {
			t.Errorf("%s: err = %v", nome, err)
		}
	}
	if _, err := m.op.Ver(t.Context(), sessao.Identidade{TenantID: m.a}, m.agora, PedidoDaOperacao{Assunto: OperacaoAguardando}); err == nil {
		t.Error("sem papel leu a operação")
	}
}

// Pergunta 3: um processo com vários motivos aparece uma vez; o parado de 29 dias com responsável não aparece.
func TestOperacao_Processos(t *testing.T) {
	m := novaMesaOperacao(t)
	ana := m.sessoes["ana"].UsuarioID
	contato := inserir(t, m.pool, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, 'Cliente Um') RETURNING id`, m.a)
	pasta := m.pasta(t, m.a, "Cliente Um", ana, nil, false)
	inserir(t, m.pool, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`, m.a, pasta, contato)
	tres := m.processo(t, m.a, "11111111120268260100", contato, 45, -2)
	m.audiencia(t, pasta, tres, m.agora.AddDate(0, 0, 3), nil)
	m.processo(t, m.a, "22222222220268260100", contato, 29, 20)
	m.processo(t, m.a, "33333333320268260100", nil, 1, nil)
	m.processo(t, m.sessoes["outro"].TenantID, "44444444420268260100", nil, 90, -5)
	p := m.ver(t, "beto", OperacaoProcessos, "", "").parte(t, "processos que precisam de atenção")
	if p.Total != 2 || p.Incompleta {
		t.Fatalf("processos = %+v", p)
	}
	if it := p.Itens[0]; len(it.Motivos) != 3 || it.Link != "/processos?aberto="+tres.String() || it.Tempo != "2 dias de atraso" ||
		it.Responsavel != "Ana" || it.Cliente != "Cliente Um" {
		t.Errorf("três motivos = %+v", it)
	}
	if it := p.Itens[1]; !slices.Equal(it.Motivos, []string{motivoSemResponsavel}) || it.Responsavel != ninguemDefinido {
		t.Errorf("sem responsável = %+v", it)
	}
	if p = m.ver(t, "admin", OperacaoProcessos, "ana", "").parte(t, "processos que precisam de atenção"); p.Total != 1 || p.SemResponsavel != 1 {
		t.Errorf("de Ana = %+v", p)
	}
}

// Pergunta 4: pasta, processo e tarefa pelo termo, sem acento; ninguém definido é dito.
func TestOperacao_Responsavel(t *testing.T) {
	m := novaMesaOperacao(t)
	m.pasta(t, m.a, "José da Conceição", m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID, false)
	m.pasta(t, m.a, "Outra Pasta", nil, nil, false)
	m.processo(t, m.a, "11111111120268260100", nil, 1, nil)
	m.tarefaAberta(t, m.a, "Ligar para José Conceição", m.sessoes["beto"].UsuarioID, nil, nil, "pendente")
	v := m.ver(t, "beto", OperacaoResponsavel, "", "jose conceicao")
	if p := v.parte(t, "pastas"); p.Total != 1 || p.Itens[0].Responsavel != "Ana, Beto" {
		t.Errorf("pastas = %+v", p)
	}
	if p := v.parte(t, "tarefas abertas"); p.Total != 1 || p.Itens[0].Responsavel != "Beto" {
		t.Errorf("tarefas = %+v", p)
	}
	if p := m.ver(t, "beto", OperacaoResponsavel, "", "11111111120268260100").parte(t, "processos"); p.Total != 1 || p.Itens[0].Responsavel != ninguemDefinido {
		t.Errorf("processos = %+v", p)
	}
	if v = m.ver(t, "beto", OperacaoResponsavel, "", "inexistente"); v.Vazio != "Nada encontrado com esse termo." {
		t.Errorf("sem achado = %+v", v)
	}
	if _, err := m.op.Ver(t.Context(), m.sessoes["beto"], m.agora, PedidoDaOperacao{OperacaoResponsavel, "", " de "}); err == nil {
		t.Error("termo sem palavra passou")
	}
}
