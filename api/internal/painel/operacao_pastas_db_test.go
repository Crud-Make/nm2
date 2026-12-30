package painel

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// pendenciaDe abre uma pendência com tantos dias.
func (m *mesaOperacao) pendenciaDe(t *testing.T, tenant, pasta pgtype.UUID, tipo, texto string, dias int, resolvida bool) {
	t.Helper()
	id := m.pendencia(t, tenant, pasta, tipo, texto, resolvida)
	inserir(t, m.pool, `UPDATE pendencias_cliente SET criado_em = $2 WHERE id = $1 RETURNING id`, id, m.agora.AddDate(0, 0, -dias))
}

// tela lê uma rota de outro módulo com a sessão de quem pergunta, para comparar o número.
func (m *mesaOperacao) tela(t *testing.T, quem, caminho string, destino any) {
	t.Helper()
	m.h = servidor.New(m.pool, "teste", slices.Concat(controladoria.RotasPasta077(m.sessoes, m.pool, nil, nil), audiencia.Rotas(m.sessoes, m.pool),
		controladoria.Rotas(m.sessoes, m.pool, nomesVazios), processo.Rotas(m.sessoes, m.pool, nil, nil), RotasInformes(m.sessoes, m.pool))...)
	rec := m.pedir(t, quem, http.MethodGet, caminho, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: %d %s", caminho, rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), destino); err != nil {
		t.Fatal(err)
	}
}

// Spec 115, itens 13 e 15: as abertas da mais antiga para a mais nova, com o total da tela, para todo papel.
func TestOperacao_Pendencias(t *testing.T) {
	m := novaMesaOperacao(t)
	outro := m.sessoes["outro"].TenantID
	maria := m.pasta(t, m.a, "Maria", m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID, false)
	joana := m.pasta(t, m.a, "Joana", nil, nil, false)
	for i := range 33 {
		m.pendenciaDe(t, m.a, maria, "divergencia", fmt.Sprintf("Pendência %02d", i), i+1, false)
	}
	m.pendenciaDe(t, m.a, joana, "sem_processo", "Falta achar o processo", 90, false)
	m.pendenciaDe(t, m.a, maria, "outro", "já resolvida", 200, true)
	m.pendenciaDe(t, m.a, m.pasta(t, m.a, "Arquivada", nil, nil, true), "outro", "da arquivada", 300, false)
	m.pendenciaDe(t, outro, m.pasta(t, outro, "Do B", nil, nil, false), "outro", "do outro escritório", 400, false)

	naTela := 0
	for _, pasta := range []pgtype.UUID{maria, joana} {
		var l struct{ Itens []controladoria.Pendencia }
		m.tela(t, "ana", "/v1/clientes/"+pasta.String()+"/pendencias", &l)
		for _, p := range l.Itens {
			if p.ResolvidaEm == "" {
				naTela++
			}
		}
	}
	for _, quem := range []string{"ana", "admin"} {
		p := m.ver(t, quem, OperacaoPendencias, "", "").parte(t, "pendências das pastas")
		if p.Total != naTela || p.Total != 34 || len(p.Itens) != maxItensOperacao || p.ForaDaLista != 4 {
			t.Fatalf("%s: total = %d, tela = %d, itens = %d, fora = %d", quem, p.Total, naTela, len(p.Itens), p.ForaDaLista)
		}
		if it := p.Itens[0]; it.Nome != "Falta achar o processo" || it.Cliente != "Joana" || it.Motivos[0] != "Sem processo" ||
			it.Quando != "desde "+m.agora.AddDate(0, 0, -90).Format(formatoDia) || it.Tempo != "há 90 dias" ||
			it.Responsavel != ninguemDefinido || it.Link != "/controladoria/"+joana.String()+"?aba=pendencias" {
			t.Errorf("%s: a mais antiga = %+v", quem, it)
		}
		if a, b := p.Itens[1], p.Itens[29]; a.Nome != "Pendência 32" || a.Responsavel != "Ana, Beto" || b.Nome != "Pendência 04" {
			t.Errorf("%s: ordem = %q (%s) até %q", quem, a.Nome, a.Responsavel, b.Nome)
		}
	}
	if p := m.ver(t, "beto", OperacaoPendencias, "ana", "").parte(t, "pendências das pastas"); p.Total != 33 || p.SemResponsavel != 1 {
		t.Errorf("de Ana: total = %d, sem responsável = %d", p.Total, p.SemResponsavel)
	}
	if p := m.ver(t, "admin", OperacaoPendencias, "eu", "").parte(t, "pendências das pastas"); p.Total != 0 || p.SemResponsavel != 1 {
		t.Errorf("de quem não tem pasta: %+v", p)
	}
}

// Spec 115, item 14: cada pasta uma vez, com o que falta, da falta mais antiga para a mais nova.
func TestOperacao_Documentos(t *testing.T) {
	m := novaMesaOperacao(t)
	outro := m.sessoes["outro"].TenantID
	pasta := func(tenant pgtype.UUID, nome string, advogado any, arquivada bool, dias int, status string, rotulos ...string) pgtype.UUID {
		id := m.pasta(t, tenant, nome, advogado, nil, arquivada)
		for i, r := range rotulos {
			m.itemBarema(t, tenant, id, r, i+1, status)
		}
		if _, err := m.pool.Exec(t.Context(), `UPDATE itens_barema SET criado_em = $2 WHERE cliente_id = $1`, id, m.agora.AddDate(0, 0, -dias)); err != nil {
			t.Fatal(err)
		}
		return id
	}
	pasta(m.a, "Nova", m.sessoes["ana"].UsuarioID, false, 3, "pendente", "Contrato")
	velha := pasta(m.a, "Velha", nil, false, 60, "pendente", "RG", "CPF")
	pasta(m.a, "Completa", nil, false, 90, "recebido", "RG")
	pasta(m.a, "Arquivada", nil, true, 90, "pendente", "RG")
	pasta(outro, "Do B", nil, false, 90, "pendente", "RG")
	p := m.ver(t, "beto", OperacaoDocumentos, "", "").parte(t, "pastas com documento faltando")
	conferirNomes(t, "documentos", p.Itens, "Faltam RG, CPF", "Faltam Contrato")
	if it := p.Itens[0]; p.Total != 2 || it.Cliente != "Velha" || it.Tempo != "há 60 dias" || it.Responsavel != ninguemDefinido ||
		it.Link != "/controladoria/"+velha.String()+"?aba=barema" {
		t.Errorf("documentos = %+v", p)
	}
	if p = m.ver(t, "beto", OperacaoDocumentos, "ana", "").parte(t, "pastas com documento faltando"); p.Total != 1 || p.SemResponsavel != 1 {
		t.Errorf("de Ana = %+v", p)
	}
	pasta(m.a, "Longa", nil, false, 1, "pendente", "RG", "CPF", "CTPS", "Extrato", "Laudo", "Procuração")
	if p = m.ver(t, "beto", OperacaoDocumentos, "", "procuracao").parte(t, "pastas com documento faltando"); p.Total != 1 || p.Itens[0].Cliente != "Longa" {
		t.Errorf("pelo sexto documento, que o título não mostra = %+v", p)
	}
}

// Spec 115, item 14: todas as próximas, também depois dos 7 dias, com o total do filtro da tela.
func TestOperacao_Audiencias(t *testing.T) {
	m := novaMesaOperacao(t)
	m.agora = time.Now() // o filtro da tela usa o relógio do banco
	if v := m.ver(t, "ana", OperacaoAudiencias, "", ""); v.Vazio != "Nenhuma audiência agendada de agora em diante." {
		t.Errorf("sem audiência = %+v", v)
	}
	ana := m.sessoes["ana"].UsuarioID
	pasta := m.pasta(t, m.a, "Maria", nil, nil, false)
	proc := m.processo(t, m.a, "11111111120268260100", nil, 1, nil)
	for _, dias := range []int{400, 40, 2, -1} {
		m.audiencia(t, pasta, proc, m.agora.AddDate(0, 0, dias), ana)
	}
	m.audiencia(t, pasta, proc, m.agora.AddDate(0, 0, 1), nil)
	inserir(t, m.pool, `UPDATE audiencias SET status = 'cancelada' WHERE tenant_id = $1 AND data_hora = $2 RETURNING id`, m.a, m.agora.AddDate(0, 0, 40))
	var naTela audiencia.Pagina
	m.tela(t, "ana", "/v1/audiencias?proximas=true", &naTela)
	v := m.ver(t, "ana", OperacaoAudiencias, "", "")
	p := v.parte(t, "próximas audiências")
	if p.Total != 3 || int64(p.Total) != naTela.Total || p.Incompleta || v.Vazio != "" {
		t.Fatalf("tela = %d, audiências = %+v", naTela.Total, v)
	}
	for i, dias := range []int{1, 2, 400} {
		if it := p.Itens[i]; it.Quando != m.agora.AddDate(0, 0, dias).In(fusoSP).Format(formatoHora) || it.Link != "/audiencias/"+naTela.Itens[i].ID {
			t.Errorf("%dª = %+v", i+1, it)
		}
	}
	if p = m.ver(t, "beto", OperacaoAudiencias, "ana", "").parte(t, "próximas audiências"); p.Total != 2 || p.SemResponsavel != 1 {
		t.Errorf("de Ana = %+v", p)
	}
	if v = m.ver(t, "outro", OperacaoAudiencias, "", ""); v.Vazio == "" {
		t.Errorf("outro escritório = %+v", v)
	}
}

// montarCarteira deixa 12 pastas (duas sem ninguém ativo), 3 processos ativos e 4 tarefas abertas; o resto não conta.
func montarCarteira(t *testing.T) *mesaOperacao {
	t.Helper()
	m := novaMesaOperacao(t)
	ana, beto, outro := m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID, m.sessoes["outro"].TenantID
	contato := inserir(t, m.pool, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, 'Cliente 01') RETURNING id`, m.a)
	for i := range 10 {
		pasta := m.pasta(t, m.a, fmt.Sprintf("Cliente %02d", i+1), ana, beto, false)
		if i == 0 {
			inserir(t, m.pool, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`, m.a, pasta, contato)
			inserir(t, m.pool, `UPDATE clientes SET status = 'concluido' WHERE id = $1 RETURNING id`, pasta)
		}
	}
	m.pasta(t, m.a, "Zuleica", nil, nil, false)
	m.pasta(t, m.a, "De quem saiu", m.inativo, nil, false)
	m.pasta(t, m.a, "Arquivada", nil, nil, true)
	m.pasta(t, outro, "Do B", nil, nil, false)
	m.processo(t, m.a, "11111111120268260100", contato, 1, nil)
	m.processo(t, m.a, "22222222220268260100", contato, 1, nil)
	m.processo(t, m.a, "33333333320268260100", nil, 1, nil)
	for cnj, situacao := range map[string]string{"44444444420268260100": processo.Arquivado, "55555555520268260100": processo.Suspenso} {
		inserir(t, m.pool, `UPDATE processos SET situacao = $2 WHERE id = $1 RETURNING id`, m.processo(t, m.a, cnj, nil, 1, nil), situacao)
	}
	m.processo(t, outro, "66666666620268260100", nil, 1, nil)
	m.tarefaAberta(t, m.a, "Sem prazo", ana, nil, nil, "pendente")
	m.tarefaAberta(t, m.a, "Vencida", ana, nil, m.agora.AddDate(0, 0, -2), "em_andamento")
	m.tarefaAberta(t, m.a, "Do Beto", beto, nil, m.agora.AddDate(0, 0, 5), "pendente")
	m.tarefaAberta(t, m.a, "De ninguém", nil, nil, nil, "pendente")
	m.tarefaAberta(t, m.a, "Feita", ana, nil, nil, "concluida")
	inserir(t, m.pool, `UPDATE tarefas SET arquivada_em = now() WHERE id = $1 RETURNING id`, m.tarefaAberta(t, m.a, "Guardada", nil, nil, nil, "pendente"))
	m.tarefaAberta(t, outro, "Do B", nil, nil, nil, "pendente")
	return m
}

// Spec 115, itens 14d e 15: os totais das telas, os sem responsável primeiro e a lista cortada sem mudar o total.
func TestOperacao_Carteira(t *testing.T) {
	m := montarCarteira(t)
	v := m.ver(t, "admin", OperacaoCarteira, "", "")
	clientes, processos, tarefas := v.parte(t, "clientes"), v.parte(t, "processos ativos"), v.parte(t, "tarefas abertas")
	var naTela struct {
		Total int
		Itens []struct{ ID string }
	}
	if m.tela(t, "admin", "/v1/clientes?pagina=1&porPagina=5", &naTela); clientes.Total != naTela.Total || clientes.Total != 12 {
		t.Errorf("clientes = %d, na tela %d", clientes.Total, naTela.Total)
	}
	if m.tela(t, "admin", "/v1/processos?situacao=ativo", &naTela); processos.Total != len(naTela.Itens) || processos.Total != 3 {
		t.Errorf("processos = %d, na tela %d", processos.Total, len(naTela.Itens))
	}
	if len(clientes.Itens) != maxItensPorParte || clientes.ForaDaLista != 2 || !strings.Contains(clientes.Regra, "quantos são é o total") {
		t.Errorf("corte = %d itens, %d fora, regra %q", len(clientes.Itens), clientes.ForaDaLista, clientes.Regra)
	}
	conferirNomes(t, "clientes", clientes.Itens[:3], "De quem saiu", "Zuleica", "Cliente 01")
	conferirNomes(t, "tarefas", tarefas.Itens, "De ninguém", "Vencida", "Do Beto", "Sem prazo")
	for _, p := range []ParteDaOperacao{clientes, processos, tarefas} {
		sem := map[string]int{"clientes": 2, "processos ativos": 1, "tarefas abertas": 1}[p.Nome]
		if p.motivo(motivoSemResponsavel) != sem || p.motivo("com responsável") != p.Total-sem || p.Itens[0].Motivos[0] != motivoSemResponsavel ||
			p.Itens[0].Responsavel != ninguemDefinido || p.Itens[sem].Motivos[0] == motivoSemResponsavel {
			t.Errorf("%s sem responsável = %+v", p.Nome, p)
		}
	}
	if it := clientes.Itens[2]; !slices.Equal(it.Motivos, []string{"com responsável", "advogado Ana", "estagiário Beto", "pasta concluída"}) ||
		it.Responsavel != "Ana, Beto" || clientes.motivo("pasta concluída") != 1 || !strings.HasPrefix(it.Link, "/controladoria/") {
		t.Errorf("pasta com os dois = %+v", it)
	}
	if it := processos.Itens[1]; it.Responsavel != "Ana, Beto" || it.Cliente != "Cliente 01" {
		t.Errorf("processo pela pasta do cliente = %+v", it)
	}
}

// Spec 115, item 14d: com o nome, só o que está com a pessoa; as tarefas são as da tela dela, e as de colega o atendente não vê.
func TestOperacao_CarteiraDeUmaPessoa(t *testing.T) {
	m := montarCarteira(t)
	conferir := func(caso string, v Operacao, clientes, processos, tarefas [2]int) {
		t.Helper()
		for nome, quero := range map[string][2]int{"clientes": clientes, "processos ativos": processos, "tarefas abertas": tarefas} {
			if p := v.parte(t, nome); p.Total != quero[0] || p.SemResponsavel != quero[1] || len(p.PorPessoa) != 0 {
				t.Errorf("%s: %s = %d e %d sem responsável, quero %v", caso, nome, p.Total, p.SemResponsavel, quero)
			}
		}
	}
	conferir("admin vê a Ana", m.ver(t, "admin", OperacaoCarteira, "Ana", ""), [2]int{10, 2}, [2]int{2, 1}, [2]int{2, 1})
	conferir("minha, do admin", m.ver(t, "admin", OperacaoCarteira, "eu", ""), [2]int{0, 2}, [2]int{0, 1}, [2]int{0, 1})
	minha := m.ver(t, "ana", OperacaoCarteira, "eu", "")
	conferir("minha, da Ana", minha, [2]int{10, 2}, [2]int{2, 1}, [2]int{2, 1})
	var tela PendenciasDaEquipe
	m.tela(t, "ana", "/v1/painel/pendencias-equipe", &tela)
	naTela := slices.DeleteFunc(tela.Pessoas[0].Itens, func(it ItemPendente) bool { return it.Tipo != itemTarefa })
	if n := minha.parte(t, "tarefas abertas").Total; n != len(naTela) || minha.Visao != "só o que é de quem perguntou" {
		t.Errorf("tarefas da Ana = %d, na tela %d, visão %q", n, len(naTela), minha.Visao)
	}
	todos := m.ver(t, "ana", OperacaoCarteira, "", "")
	conferirNomes(t, "tarefas do atendente", todos.parte(t, "tarefas abertas").Itens, "De ninguém", "Vencida", "Sem prazo")
	if p := todos.parte(t, "clientes"); p.Total != 12 || !strings.Contains(todos.Visao, "menos as tarefas dos colegas") {
		t.Errorf("escritório para o atendente = %d, visão %q", p.Total, todos.Visao)
	}
	if v := m.ver(t, "ana", OperacaoCarteira, "beto", ""); len(v.Partes) != 2 || v.parte(t, "clientes").Total != 10 || !strings.Contains(v.Visao, "menos as tarefas dos colegas") {
		t.Errorf("atendente vê o colega = %+v", v)
	}
	_, err := m.op.Ver(t.Context(), m.sessoes["admin"], m.agora, PedidoDaOperacao{Assunto: OperacaoCarteira, Pessoa: "Zeca"})
	if err == nil || !strings.Contains(err.Error(), "Não achei essa pessoa na equipe") {
		t.Errorf("pessoa que não existe: %v", err)
	}
}

// Spec 115, seção C: o termo filtra antes do corte; sem ele, a pendência mais nova das 35 fica fora da lista.
func TestOperacao_TermoAntesDoCorte(t *testing.T) {
	m := novaMesaOperacao(t)
	outra := m.pasta(t, m.a, "Maria Fictícia", m.sessoes["ana"].UsuarioID, nil, false)
	for i := range 34 {
		m.pendenciaDe(t, m.a, outra, "divergencia", fmt.Sprintf("Pendência %02d", i), i+2, false)
	}
	m.pendenciaDe(t, m.a, m.pasta(t, m.a, "Quitéria Umbuzeiro", nil, nil, false), "sem_processo", "Falta o comprovante", 1, false)
	p := m.ver(t, "beto", OperacaoPendencias, "", "").parte(t, "pendências das pastas")
	if p.Total != 35 || slices.ContainsFunc(p.Itens, func(it ItemOperacao) bool { return it.Cliente == "Quitéria Umbuzeiro" }) {
		t.Fatalf("sem termo ela tinha de ficar fora do corte: %+v", p)
	}
	v := m.ver(t, "beto", OperacaoPendencias, "", "quiteria umbuzeiro")
	p = v.parte(t, "pendências das pastas")
	conferirNomes(t, "da cliente", p.Itens, "Falta o comprovante")
	if p.Total != 1 || p.ForaDaLista != 0 || !slices.Equal(p.PorMotivo, []TotalPorNome{{"Sem processo", 1}}) || v.Vazio != "" ||
		!strings.Contains(v.Visao, `só o que tem "quiteria umbuzeiro"`) {
		t.Errorf("com o termo = %+v", v)
	}
	if p = m.ver(t, "beto", OperacaoPendencias, "", "comprovante").parte(t, "pendências das pastas"); p.Total != 1 {
		t.Errorf("pelo título = %+v", p)
	}
	if p = m.ver(t, "beto", OperacaoPendencias, "ana", "umbuzeiro").parte(t, "pendências das pastas"); p.Total != 0 || p.SemResponsavel != 1 {
		t.Errorf("de Ana, com o termo = %+v", p)
	}
	var recusa RecusaDaOperacao
	if _, err := m.op.Ver(t.Context(), m.sessoes["beto"], m.agora, PedidoDaOperacao{Assunto: OperacaoPendencias, Termo: " de "}); !errors.As(err, &recusa) {
		t.Errorf("termo sem palavra: err = %v", err)
	}
}

// Sem nada com o termo, nenhum assunto pode dizer que o escritório está sem pendência.
func TestOperacao_TermoSemNada(t *testing.T) {
	m := montarHoje(t)
	m.conversa(t, m.a, "Na fila", "entrada", m.agora.AddDate(0, 0, -20), true)
	m.tarefaCom(t, m.a, "Urgente e parada", m.sessoes["ana"].UsuarioID, "urgente", nil, m.agora.AddDate(0, 0, -30))
	m.pendenciaDe(t, m.a, m.pasta(t, m.a, "Maria Fictícia", nil, nil, false), "outro", "Pendência", 3, false)
	for assunto := range leituras {
		if v := m.ver(t, "admin", assunto, "todos", ""); v.Vazio != "" {
			t.Errorf("%s sem termo tinha de ter o que mostrar: %+v", assunto, v)
		}
		v := m.ver(t, "admin", assunto, "todos", "Quitéria Umbuzeiro")
		if v.Vazio != nadaDoTermoNoAssunto || slices.ContainsFunc(v.Partes, func(p ParteDaOperacao) bool { return p.Total+p.SemResponsavel+len(p.PorPessoa) > 0 }) {
			t.Errorf("%s = %+v", assunto, v)
		}
	}
}

// Nome escrito de ouvido, em qualquer assunto, diz qual é o cliente parecido; o que existe como foi escrito, e só não tem nada no assunto,
// não vira outro.
func TestOperacao_NomeParecidoNoAssunto(t *testing.T) {
	m := montarHoje(t)
	m.pendenciaDe(t, m.a, m.pasta(t, m.a, "Quitéria Umbuzeiro", nil, nil, false), "outro", "Assinar", 3, false)
	m.pasta(t, m.a, "Bras Fictício", nil, nil, false)
	m.pendenciaDe(t, m.a, m.pasta(t, m.a, "Braz Fictício", nil, nil, false), "outro", "Assinar", 3, false)
	m.pasta(t, m.a, "Luiz Arquivado", nil, nil, true)
	m.pendenciaDe(t, m.a, m.pasta(t, m.a, "Luis Arquivado", nil, nil, false), "outro", "Assinar", 3, false)
	m.pasta(t, novoTenant(t, m.pool), "Teodora Catingueira", nil, nil, false)
	for termo, parecido := range map[string]string{
		"Quiteria Umbuseiro": "Quitéria Umbuzeiro", "Dona Quiteria Umbuseiro": "Quitéria Umbuzeiro", "Bras Fictício": "",
		"Teodora Catinguera": "", // o parecido é de outro escritório
	} {
		v := m.ver(t, "admin", OperacaoPendencias, "todos", termo)
		aviso, tem := strings.CutPrefix(v.Vazio, nadaDoTermoNoAssunto)
		if !tem || (aviso != "") != (parecido != "") || !strings.Contains(aviso, parecido) || len(v.NaoResponderam) > 0 {
			t.Errorf("%q: vazio = %q, não responderam %v", termo, v.Vazio, v.NaoResponderam)
		}
	}
}

func TestOperacao_ArquivadaNoAssunto(t *testing.T) {
	m := novaMesaOperacao(t)
	m.pasta(t, m.a, "Luiz Arquivado", nil, nil, true)
	m.pendenciaDe(t, m.a, m.pasta(t, m.a, "Luis Arquivado", nil, nil, false), "outro", "Assinar", 3, false)
	v := m.ver(t, "admin", OperacaoPendencias, "todos", "Luiz Arquivado")
	if v.Vazio != soArquivada || !strings.Contains(v.PastaArquivada, "arquivada a pasta de Luiz Arquivado") || len(v.NaoResponderam) > 0 {
		t.Errorf("arquivada = %q, vazio = %q, não responderam %v", v.PastaArquivada, v.Vazio, v.NaoResponderam)
	}
}

// O sobrenome curto também separa as pessoas: sem ele, a pendência de qualquer Maria sairia como se fosse da Maria Sá.
func TestOperacao_SobrenomeCurto(t *testing.T) {
	m := montarHoje(t)
	for _, nome := range []string{"Maria Sá", "Maria Fictícia"} {
		m.pendenciaDe(t, m.a, m.pasta(t, m.a, nome, nil, nil, false), "outro", "Pendência de "+nome, 3, false)
	}
	for termo, quer := range map[string]int{"Maria Sá": 1, "a dra. Maria": 2, "Maria de Sá": 1} {
		if v := m.ver(t, "admin", OperacaoPendencias, "todos", termo); len(v.Partes) != 1 || v.Partes[0].Total != quer {
			t.Errorf("%q = %+v", termo, v.Partes)
		}
	}
}

// O processo é achado como na tela: pelo contato, pelo nome da pasta, pela parte contrária e pelo número, com ou sem pontos.
func TestOperacao_TermoNosProcessos(t *testing.T) {
	m := montarHoje(t) // a pasta tem prazo hoje no 1111111 e amanhã no 2222222, e audiência hoje e amanhã
	inserir(t, m.pool, `UPDATE contatos SET nome = 'Telefone da Filha' WHERE tenant_id = $1 AND nome = 'Cliente Um' RETURNING id`, m.a)
	pasta := inserir(t, m.pool, `UPDATE clientes SET nome = 'Quitéria Umbuzeiro' WHERE tenant_id = $1 AND nome = 'Cliente Um' RETURNING id`, m.a)
	inserir(t, m.pool, `UPDATE tarefas SET cliente_id = $2 WHERE tenant_id = $1 AND descricao = 'Reunião interna' RETURNING id`, m.a, pasta)
	solto := m.processo(t, m.a, "77777777720268260100", nil, 60, 3) // sem contato: o cliente só aparece na audiência
	inserir(t, m.pool, `UPDATE processos SET parte_contraria = 'Banco Fictício' WHERE id = $1 RETURNING id`, solto)
	m.audiencia(t, pasta, solto, m.agora.AddDate(0, 0, 2), nil)
	m.processo(t, m.a, "88888888820268260100", nil, 60, 0)
	for termo, quero := range map[string]struct {
		atencao int
		hoje    []int
	}{
		"quiteria umbuzeiro":        {3, []int{1, 1, 0, 1, 0}},
		"telefone filha":            {2, []int{1, 0, 0, 0, 0}},
		"banco ficticio":            {1, []int{0, 0, 0, 0, 0}},
		"1111111-11.2026.8.26.0100": {1, []int{1, 1, 0, 0, 0}},
		"11111111120268260100":      {1, []int{1, 1, 0, 0, 0}},
	} {
		if p := m.ver(t, "beto", OperacaoProcessos, "", termo).parte(t, "processos que precisam de atenção"); p.Total != quero.atencao {
			t.Errorf("%s: processos = %+v", termo, p)
		}
		var hoje []int
		for _, p := range m.ver(t, "admin", OperacaoHoje, "", termo).Partes { // sem dizer a pessoa: o dia do cliente, não o de quem pergunta
			hoje = append(hoje, p.Total)
		}
		if !slices.Equal(hoje, quero.hoje) {
			t.Errorf("%s: hoje = %v, quero %v", termo, hoje, quero.hoje)
		}
	}
	it := m.ver(t, "admin", OperacaoHoje, "", "quiteria umbuzeiro").parte(t, "prazos de processo").Itens[0]
	if it.Cliente != "Telefone da Filha" {
		t.Errorf("o prazo não diz o cliente: %+v", it)
	}
	if j := m.ver(t, "admin", OperacaoProcessos, "", "quiteria umbuzeiro").Janela; strings.Contains(j, "próximo prazo") {
		t.Errorf("o próximo prazo é de outro cliente: %q", j)
	}
	if j := m.ver(t, "admin", OperacaoProcessos, "", "banco ficticio").Janela; !strings.Contains(j, "(em 3 dias), no processo 7777777") {
		t.Errorf("o próximo prazo é dele: %q", j)
	}
}

// Spec 115, seção C: a audiência diz o tipo e, só quando existem, o local e o link da sala.
func TestOperacao_AudienciaTipoLocalESala(t *testing.T) {
	m := montarHoje(t)
	inserir(t, m.pool, `UPDATE audiencias SET tipo = 'instrucao_julgamento', local = 'Fórum Fictício, sala 2', link = 'https://sala.example/1', titulo = 'Caso Casa Azul'
		WHERE tenant_id = $1 AND data_hora = $2 RETURNING id`, m.a, m.agora.Add(3*time.Hour))
	for assunto, parte := range map[string]string{OperacaoHoje: "audiências de hoje", OperacaoAudiencias: "próximas audiências"} {
		it := m.ver(t, "admin", assunto, "todos", "").parte(t, parte).Itens[0]
		if it.Tipo != "Instrução e Julgamento" || it.Local != "Fórum Fictício, sala 2" || it.Sala != "https://sala.example/1" || !strings.HasPrefix(it.Link, "/audiencias/") {
			t.Errorf("%s = %+v", assunto, it)
		}
	}
	if p := m.ver(t, "admin", OperacaoAudiencias, "", "casa azul").parte(t, "próximas audiências"); p.Total != 1 {
		t.Errorf("pelo título = %+v", p)
	}
	sem := m.ver(t, "admin", OperacaoAudiencias, "", "").parte(t, "próximas audiências").Itens[1]
	b, err := json.Marshal(sem)
	if err != nil || sem.Tipo != "Una" || strings.Contains(string(b), `"local"`) || strings.Contains(string(b), "linkDaSala") {
		t.Errorf("sem local = %s (%v)", b, err)
	}
	if r := audiencia.RotuloDoTipo("pericia_medica"); r != "pericia medica" {
		t.Errorf("tipo criado pelo escritório = %q", r)
	}
}
