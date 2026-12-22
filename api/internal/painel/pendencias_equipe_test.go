package painel

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 096, critérios 1 a 5: documento faltando e pendência para advogado e estagiário da pasta, tarefa para cada
// responsável, fatal primeiro, só a própria lista para quem não é admin, "Sem responsável" só para o admin e nada
// arquivado, resolvido, recebido, concluído ou de outro escritório.

func (m mesaLembretes) pasta(t *testing.T, tenant pgtype.UUID, nome string, adv, est any, arquivada bool) pgtype.UUID {
	t.Helper()
	return inserir(t, m.pool, `INSERT INTO clientes (tenant_id, nome, advogado_id, estagiario_id, arquivado_em)
		VALUES ($1, $2, $3, $4, CASE WHEN $5::boolean THEN now() END) RETURNING id`, tenant, nome, adv, est, arquivada)
}

func (m mesaLembretes) itemBarema(t *testing.T, tenant, cliente pgtype.UUID, rotulo string, ordem int, status string) {
	t.Helper()
	inserir(t, m.pool, `INSERT INTO itens_barema (tenant_id, cliente_id, modelo_nome, rotulo, ordem, status)
		VALUES ($1, $2, 'Documentação Básica', $3, $4, $5) RETURNING id`, tenant, cliente, rotulo, ordem, status)
}

func (m mesaLembretes) pendencia(t *testing.T, tenant, cliente pgtype.UUID, tipo, texto string, resolvida bool) pgtype.UUID {
	t.Helper()
	return inserir(t, m.pool, `INSERT INTO pendencias_cliente (tenant_id, cliente_id, tipo, descricao, resolvida_em)
		VALUES ($1, $2, $3, $4, CASE WHEN $5::boolean THEN now() END) RETURNING id`, tenant, cliente, tipo, texto, resolvida)
}

func (m mesaLembretes) tarefaAberta(t *testing.T, tenant pgtype.UUID, desc string, resp, cliente any, prazo any, status string) pgtype.UUID {
	t.Helper()
	return inserir(t, m.pool, `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, cliente_id, prazo, status,
		concluida_em) VALUES ($1, $2, 'pessoa', $3, $4, $5, $6, CASE WHEN $6 = 'concluida' THEN now() END) RETURNING id`,
		tenant, desc, resp, cliente, prazo, status)
}

func (m mesaLembretes) pendenciasDe(t *testing.T, quem string) []PessoaComPendencias {
	t.Helper()
	rec := m.pedir(t, quem, http.MethodGet, "/v1/painel/pendencias-equipe", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: GET = %d %s", quem, rec.Code, rec.Body)
	}
	var p PendenciasDaEquipe
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return p.Pessoas
}

func linhaDe(ps []PessoaComPendencias, nome string) *PessoaComPendencias {
	for i := range ps {
		if ps[i].Nome == nome {
			return &ps[i]
		}
	}
	return nil
}

// montarEscritorio: Maria (Ana advogada, Beto estagiário) sem RG e com divergência; pasta sem ninguém; uma arquivada.
func (m mesaLembretes) montarEscritorio(t *testing.T) (maria, fatal pgtype.UUID) {
	t.Helper()
	a, ana, beto := m.sessoes["admin"].TenantID, m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	maria = m.pasta(t, a, "Maria", ana, beto, false)
	m.itemBarema(t, a, maria, "RG", 1, "pendente")
	m.itemBarema(t, a, maria, "CPF", 2, "recebido")
	m.pendencia(t, a, maria, "divergencia", "CPF do contrato diferente do RG", false)
	m.pendencia(t, a, maria, "outro", "já resolvida", true)
	orfa := m.pasta(t, a, "Joana", nil, nil, false)
	m.itemBarema(t, a, orfa, "Procuração", 1, "pendente")
	velha := m.pasta(t, a, "Arquivada", ana, beto, true)
	m.itemBarema(t, a, velha, "RG", 1, "pendente")
	m.pendencia(t, a, velha, "outro", "da arquivada", false)
	fatal = m.tarefaAberta(t, a, "Contestação", beto, maria, time.Now().Add(20*time.Hour), "pendente")
	m.tarefaAberta(t, a, "Recurso", beto, nil, time.Now().Add(10*24*time.Hour), "em_andamento")
	m.tarefaAberta(t, a, "Feita", beto, nil, time.Now().Add(time.Hour), "concluida")
	m.tarefaAberta(t, a, "Sem dono", nil, nil, nil, "pendente")
	b := m.sessoes["outro"].TenantID
	dob := m.pasta(t, b, "Do B", m.sessoes["outro"].UsuarioID, nil, false)
	m.itemBarema(t, b, dob, "RG", 1, "pendente")
	return maria, fatal
}

func TestPendenciasEquipe_DocumentoPendenciaETarefaParaCadaUm(t *testing.T) {
	m := novaMesaInformes(t)
	maria, fatal := m.montarEscritorio(t)
	ana := m.pendenciasDe(t, "ana")
	if len(ana) != 1 || ana[0].Nome != "Ana" || ana[0].Total != 2 || ana[0].Fatais != 0 || len(ana[0].Itens) != 2 {
		t.Fatalf("Ana vê %+v", ana)
	}
	pend, doc := ana[0].Itens[0], ana[0].Itens[1]
	if doc.Tipo != itemDocumento || doc.ID != maria || doc.Titulo != "Faltam RG" || doc.Detalhe != "Documentação Básica" ||
		doc.ClienteNome != "Maria" || doc.Papel != papelAdvogado || doc.Destino != "/controladoria/"+maria.String()+"?aba=barema" {
		t.Fatalf("documento da Ana: %+v", doc)
	}
	if pend.Tipo != itemPendencia || pend.Titulo != "CPF do contrato diferente do RG" || pend.Detalhe != "Divergência" ||
		pend.Destino != "/controladoria/"+maria.String()+"?aba=pendencias" || pend.ClienteID == nil || *pend.ClienteID != maria {
		t.Fatalf("pendência da Ana: %+v", pend)
	}
	beto := m.pendenciasDe(t, "beto")
	if len(beto) != 1 || beto[0].Nome != "Beto" || beto[0].Total != 4 || beto[0].Fatais != 1 {
		t.Fatalf("Beto vê %+v", beto)
	}
	var tipos []string
	for _, it := range beto[0].Itens {
		tipos = append(tipos, it.Tipo+":"+it.Titulo)
	}
	quero := "[tarefa:Contestação tarefa:Recurso pendencia:CPF do contrato diferente do RG documento:Faltam RG]"
	if got := fmtSlice(tipos); got != quero {
		t.Fatalf("ordem do Beto = %s", got)
	}
	primeira := beto[0].Itens[0]
	if primeira.ID != fatal || !primeira.Fatal || primeira.Prazo == nil || primeira.Papel != papelResponsavel ||
		primeira.Destino != "/tarefas?aberto="+fatal.String() || primeira.ClienteNome != "Maria" {
		t.Fatalf("tarefa fatal: %+v", primeira)
	}
	if beto[0].Itens[3].Papel != papelEstagiario {
		t.Fatalf("documento do Beto com papel %q", beto[0].Itens[3].Papel)
	}
}

func TestPendenciasEquipe_AdminVeTodosESemResponsavel(t *testing.T) {
	m := novaMesaInformes(t)
	m.montarEscritorio(t)
	ps := m.pendenciasDe(t, "admin")
	var nomes []string
	for _, p := range ps {
		nomes = append(nomes, p.Nome)
	}
	if got := fmtSlice(nomes); got != "[Beto Ana Rita Admin Sem responsável]" {
		t.Fatalf("admin vê %s", got)
	}
	sem := ps[len(ps)-1]
	if sem.UsuarioID != nil || sem.Total != 2 || sem.Itens[0].Titulo != "Sem dono" || sem.Itens[1].ClienteNome != "Joana" {
		t.Fatalf("sem responsável: %+v", sem)
	}
	if rita := linhaDe(ps, "Rita Admin"); rita == nil || rita.Total != 0 || rita.Itens == nil {
		t.Fatalf("admin sem nada: %+v", rita)
	}
	if linhaDe(ps, "Saiu") != nil {
		t.Fatal("inativo entrou na lista")
	}
	outro := m.pendenciasDe(t, "outro")
	if len(outro) != 1 || outro[0].Nome != "Outro" || outro[0].Total != 1 || outro[0].Itens[0].ClienteNome != "Do B" {
		t.Fatalf("escritório B vê %+v", outro)
	}
}

func TestPendenciasEquipe_EscritorioVazioDevolveLinhasZeradas(t *testing.T) {
	m := novaMesaInformes(t)
	ps := m.pendenciasDe(t, "admin")
	if len(ps) != 3 {
		t.Fatalf("admin sem pendências vê %+v", ps)
	}
	for _, p := range ps {
		if p.Total != 0 || p.Fatais != 0 || len(p.Itens) != 0 || p.UsuarioID == nil {
			t.Fatalf("linha não zerada: %+v", p)
		}
	}
	if ana := m.pendenciasDe(t, "ana"); len(ana) != 1 || ana[0].Nome != "Ana" || ana[0].Total != 0 {
		t.Fatalf("Ana sem pendências vê %+v", ana)
	}
	if rec := m.pedir(t, "", http.MethodGet, "/v1/painel/pendencias-equipe", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d", rec.Code)
	}
}

func TestPendenciasEquipe_TarefaVaiParaCadaResponsavel(t *testing.T) {
	m := novaMesaInformes(t)
	a, ana, beto := m.sessoes["admin"].TenantID, m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	id := m.tarefaAberta(t, a, "Audiência", beto, nil, nil, "pendente")
	inserir(t, m.pool, `INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id) VALUES ($1, $2, $3), ($1, $2, $4)
		ON CONFLICT DO NOTHING RETURNING tarefa_id`, a, id, ana, beto)
	for _, quem := range []string{"ana", "beto"} {
		ps := m.pendenciasDe(t, quem)
		if len(ps) != 1 || ps[0].Total != 1 || ps[0].Itens[0].ID != id || ps[0].Itens[0].Papel != papelResponsavel {
			t.Fatalf("%s vê %+v", quem, ps)
		}
	}
}
