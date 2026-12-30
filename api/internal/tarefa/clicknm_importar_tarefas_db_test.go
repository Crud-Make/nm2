package tarefa

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-K: as fases de tarefas, ligações e comentários sobre as fixtures do clickupteste.

func TestImportarTarefasDoClickUp(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoCenarioImportacao(t, pool, clickupteste.Novo(t))
	e := c.execucao(pool)
	importarTudo(t, e)
	conferirTarefaT1(t, pool, c)
	conferirLigacoesEConversa(t, pool, c)
	conferirRelatorio(t, e.relatorio)
	antes := contagens(t, pool, c.tenant)

	// Rodar de novo sem mudança no ClickUp não duplica nem regrava nada (spec 102, cenário 10).
	e2 := c.execucao(pool)
	importarTudo(t, e2)
	if depois := contagens(t, pool, c.tenant); depois != antes {
		t.Fatalf("a segunda importação duplicou: %+v → %+v", antes, depois)
	}
	if n := e2.relatorio.Contagens["tarefa"]; n != nil && n.Importados+n.Atualizados != 0 {
		t.Fatalf("a segunda não devia gravar tarefa: %+v", n)
	}
}

// conferirTarefaT1 confere a tarefa completa: linha, pessoas, tag, valores, checklist, subtarefa e histórico.
func conferirTarefaT1(t *testing.T, pool *pgxpool.Pool, c cenarioImportacao) {
	t.Helper()
	t1, t1a := tarefaDoClickUp(t, pool, c.tenant, "t1"), tarefaDoClickUp(t, pool, c.tenant, "t1a")
	if !linhaDeT1(t1, c.lista) {
		t.Fatalf("t1: %+v", t1)
	}
	var d DescricaoRica
	if err := json.Unmarshal(t1.DescricaoRica, &d); err != nil || len(d.Blocos) != 5 || d.Blocos[0].Tipo != "titulo" || d.Blocos[4].Tipo != "codigo" {
		t.Fatalf("descrição rica: %s (%v)", t1.DescricaoRica, err)
	}
	if t1a.TarefaPaiID != t1.ID || !t1a.TipoID.Valid || t1a.Tipo != "tarefa" || t1a.PrazoComHora {
		t.Fatalf("subtarefa: %+v", t1a)
	}
	conferirDetalhesT1(t, pool, c, t1.ID)
}

// linhaDeT1: origem, prioridade, estimativa (ms → min), pontos, prazo com hora, status pelo mapa, início e lista.
func linhaDeT1(t1 db.Tarefa, lista pgtype.UUID) bool {
	return t1.Origem == "importacao" && t1.Prioridade == "urgente" && t1.EstimativaMin.Int32 == 90 && t1.Pontos.Int32 == 3 &&
		t1.PrazoComHora && t1.Status == "em_andamento" && t1.Inicio.Valid && t1.ListaID == lista
}

// conferirDetalhesT1 confere pessoas, tag, valores, checklist e histórico de t1.
func conferirDetalhesT1(t *testing.T, pool *pgxpool.Pool, c cenarioImportacao, t1 pgtype.UUID) {
	t.Helper()
	resp, obs, tags, err := listasDaTarefa(t.Context(), db.New(pool), c.tenant, t1)
	if err != nil || len(resp) != 1 || resp[0] != c.usuario.String() || len(obs) != 1 || obs[0] != c.bruno.String() || len(tags) != 1 {
		t.Fatalf("pessoas e tags: %v %v %v (%v)", resp, obs, tags, err)
	}
	if n := contarSQL(t, pool, `SELECT count(*) FROM tarefas_campos_valores WHERE tenant_id = $1 AND tarefa_id = $2`, c.tenant, t1); n != 9 {
		t.Fatalf("valores de t1: %d, quer 9", n)
	}
	if n := contarSQL(t, pool, `SELECT count(*) FROM checklist_itens i JOIN checklists k ON k.tenant_id = i.tenant_id AND k.id = i.checklist_id
		WHERE k.tenant_id = $1 AND k.tarefa_id = $2 AND i.feito_em IS NOT NULL`, c.tenant, t1); n != 1 {
		t.Fatalf("itens feitos do checklist: %d", n)
	}
	if h := historico(t, pool, c.tenant, t1); h["descricao"] != string(FonteSistema) {
		t.Fatalf("histórico com fonte sistema: %v", h)
	}
}

func conferirLigacoesEConversa(t *testing.T, pool *pgxpool.Pool, c cenarioImportacao) {
	t.Helper()
	t1, t2, t3 := tarefaDoClickUp(t, pool, c.tenant, "t1"), tarefaDoClickUp(t, pool, c.tenant, "t2"), tarefaDoClickUp(t, pool, c.tenant, "t3")
	if n := contarSQL(t, pool, `SELECT count(*) FROM tarefas_dependencias WHERE tenant_id = $1 AND tarefa_id = $2 AND espera_por_id = $3`, c.tenant, t1.ID, t2.ID); n != 1 {
		t.Fatal("t1 devia esperar por t2")
	}
	if n := contarSQL(t, pool, `SELECT count(*) FROM tarefas_relacoes WHERE tenant_id = $1 AND $2 IN (tarefa_a_id, tarefa_b_id) AND $3 IN (tarefa_a_id, tarefa_b_id)`, c.tenant, t1.ID, t3.ID); n != 1 {
		t.Fatal("t1 devia estar ligada a t3")
	}
	var resposta string
	var autor pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT texto, autor_id FROM tarefas_comentarios WHERE tenant_id = $1 AND tarefa_id = $2 AND pai_id IS NOT NULL`,
		c.tenant, t1.ID).Scan(&resposta, &autor); err != nil || autor.Valid || !strings.HasPrefix(resposta, "(do ClickUp: Carla Externa) ") {
		t.Fatalf("resposta sem par: %q %v (%v)", resposta, autor, err)
	}
	if n := contarSQL(t, pool, `SELECT count(*) FROM tarefas_comentarios WHERE tenant_id = $1 AND tarefa_id = $2 AND autor_id = $3 AND pai_id IS NULL`, c.tenant, t1.ID, c.bruno); n != 1 {
		t.Fatal("o comentário de Bruno devia ter o autor")
	}
	if n := contarSQL(t, pool, `SELECT count(*) FROM tarefas_anexos WHERE tenant_id = $1 AND tarefa_id = $2 AND nome = 'procuracao.pdf'`, c.tenant, t1.ID); n != 1 {
		t.Fatal("o anexo pequeno devia ter sido copiado")
	}
}

func conferirRelatorio(t *testing.T, r *relatorioImportacao) {
	t.Helper()
	grande, carla := false, false
	for _, f := range r.Falhas {
		grande = grande || (f.Tipo == "anexo" && f.IDExterno == "a2" && strings.Contains(f.Motivo, "100 MB") && f.TarefaIDExterno != "")
	}
	for _, p := range r.PessoasSemPar {
		carla = carla || p.Email == "carla@fora.test"
	}
	if !grande || !carla || len(r.PessoasSemPar) != 1 {
		t.Fatalf("relatório: falhas %+v, sem par %+v", r.Falhas, r.PessoasSemPar)
	}
}

func TestImportarTarefasRetomaNoMeioDaPaginacao(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoCenarioImportacao(t, pool, clickupteste.Novo(t))
	e := c.execucao(pool)
	e.cursor = cursorImportacao{Fase: faseTarefas}
	if feito, err := importarTarefas(t.Context(), e); err != nil || feito {
		t.Fatalf("primeira página: %v %v", feito, err)
	}
	// O job caiu: a rodada nova lê o cursor gravado na mesma transação da página.
	linha, err := db.New(pool).TravarImportacao(t.Context(), db.TravarImportacaoParams{TenantID: c.tenant, ID: c.importacao})
	if err != nil {
		t.Fatal(err)
	}
	var cursor cursorImportacao
	if err := json.Unmarshal(linha.Cursor, &cursor); err != nil || cursor.Lista != clickupteste.ListaID || cursor.Pagina != 1 {
		t.Fatalf("cursor gravado: %s (%v)", linha.Cursor, err)
	}
	e2 := c.execucao(pool)
	e2.cursor = cursor
	for feito := false; !feito; {
		if feito, err = importarTarefas(t.Context(), e2); err != nil {
			t.Fatal(err)
		}
	}
	if n := contagens(t, pool, c.tenant).tarefas; n != 5 {
		t.Fatalf("tarefas depois de retomar: %d, quer 5", n)
	}
	if n := e2.relatorio.Contagens["tarefa"]; n == nil || n.Importados != 3 {
		t.Fatalf("a retomada devia importar só as 3 que faltavam: %+v", n)
	}
}

func TestImportarTarefasIsolaTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	srv := clickupteste.Novo(t)
	a, b := novoCenarioImportacao(t, pool, srv), novoCenarioImportacao(t, pool, srv)
	importarTudo(t, a.execucao(pool))
	if n := contagens(t, pool, b.tenant).tarefas; n != 0 {
		t.Fatalf("a importação de A gravou %d tarefas em B", n)
	}
	importarTudo(t, b.execucao(pool))
	ta, tb := tarefaDoClickUp(t, pool, a.tenant, "t1"), tarefaDoClickUp(t, pool, b.tenant, "t1")
	if ta.ID == tb.ID || tb.ListaID != b.lista || contagens(t, pool, a.tenant) != contagens(t, pool, b.tenant) {
		t.Fatalf("t1 de A e de B: %v %v", ta.ID, tb.ID)
	}
}

func tarefaDoClickUp(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, externo string) db.Tarefa {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT id FROM tarefas WHERE tenant_id = $1 AND origem = 'importacao' AND chave_origem = $2`,
		tenant, externo).Scan(&id); err != nil {
		t.Fatalf("tarefa %s: %v", externo, err)
	}
	r, err := db.New(pool).TravarTarefa(t.Context(), db.TravarTarefaParams{TenantID: tenant, ID: id})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

type contagensImportadas struct {
	tarefas, checklists, itens, valores, dependencias, relacoes, comentarios, anexos, tipos int
}

func contagens(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) contagensImportadas {
	t.Helper()
	n := func(tabela string) int { return contar(t, pool, tabela, tenant) }
	return contagensImportadas{tarefas: n("tarefas"), checklists: n("checklists"), itens: n("checklist_itens"), valores: n("tarefas_campos_valores"),
		dependencias: n("tarefas_dependencias"), relacoes: n("tarefas_relacoes"), comentarios: n("tarefas_comentarios"),
		anexos: n("tarefas_anexos"), tipos: n("tipos_tarefa")}
}

func contarSQL(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Spec 102, cenário 15: a tarefa em várias listas entra uma vez, pela de origem; se a de origem não foi escolhida, não entra.
// O relatório aponta as duas sem o nome, uma vez cada, e não segura o marco.
func TestTarefaEmMaisDeUmaListaEntraPelaDeOrigem(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Trocar("tasks_9102_0.json", `{"tasks":[`, `{"tasks":[
		{"id":"t1","name":"Petição inicial — Silva","date_updated":"1730500000000","list":{"id":"9101"}},
		{"id":"t1a","name":"Calcular custas","parent":"t1","date_updated":"1730500000000","list":{"id":"9101"}},
		{"id":"t5","name":"Segredo de outra lista","date_updated":"1730500000000","list":{"id":"9201"}},`)
	p := it.rodarPrevia(t)
	conferirItem(t, p, itemDaPrevia{Tipo: tipoMapaTarefa, Novos: 4})
	conferirItem(t, p, itemDaPrevia{Tipo: tipoSubtarefa, Novos: 1})
	l, r := it.rodarConfirmada(t)
	var apontadas []string
	for _, f := range r.Falhas {
		if f.Tipo == "outra_lista" {
			apontadas = append(apontadas, f.IDExterno+f.Nome)
		}
	}
	slices.Sort(apontadas)
	if !slices.Equal(apontadas, []string{"t1", "t5"}) || !l.SincronizadaAte.Valid {
		t.Fatalf("apontadas = %v e marco %v; quer t1 e t5, sem nome, e o marco", apontadas, l.SincronizadaAte)
	}
	if ts := it.tarefasNoNM(t); !slices.Equal(ts, []string{"t1", "t1a", "t2", "t3", "t4"}) || it.contar(t, `SELECT count(*) FROM tarefas t
		JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id WHERE t.tenant_id = $1 AND t.chave_origem = 't1' AND l.nome = 'Processos'`) != 1 {
		t.Fatalf("tarefas = %v; quer a t1 só na lista de origem e sem a t5", ts)
	}
	it.semNome(t, "Segredo de outra lista")
}

// Spec 102, cenário 16: a conclusão tem a data do ClickUp (date_done, sem date_closed) e conta como providência sem autor; a
// que não tem data nenhuma lá fica com a da importação e não conta.
func TestConclusaoDoClickUpEProvidencia(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Trocar("tasks_9101_1.json", `"date_closed":"1730100000000"`, `"date_closed":null`)
	it.s.Trocar("tasks_9101_1.json", `"date_closed":"1729900000000"`, `"date_closed":null`)
	it.rodarAteOFim(t)
	it.executar(t, `UPDATE tarefas SET cliente_id = $2 WHERE tenant_id = $1`, it.e.cliente)
	fs, err := it.q.FeitosDoCliente(t.Context(), db.FeitosDoClienteParams{TenantID: it.e.tenant, ClienteID: it.e.cliente, VePrivado: true, Teto: 30})
	if err != nil {
		t.Fatal(err)
	}
	vistas := map[string]db.FeitosDoClienteRow{}
	for _, f := range fs {
		if f.Tipo == "conclusao" {
			vistas[f.IDClickup] = f
		}
	}
	t2, t3 := vistas["t2"], vistas["t3"]
	if !t2.Em.Time.Equal(clickup.Numero(1730100000000).Hora()) || !t2.Providencia || t2.DaImportacao || t2.Fonte != "clickup" || t2.Quem != "" {
		t.Errorf("com date_done = %+v; quer a data dela, providência do ClickUp sem autor", t2)
	}
	if t3.ID == t2.ID || t3.Providencia || !t3.DaImportacao {
		t.Errorf("sem data nenhuma = %+v; quer a hora da importação, sem ser providência", t3)
	}
}
