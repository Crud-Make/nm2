package tarefa

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// Spec 102, cenário 10: repetir, apagar, conversar, editar no meio e resolver.

const (
	tituloT1  = `"name":"Petição inicial — Silva"`
	tituloT1B = `"name":"Petição revista"`
	tituloT1C = `"name":"Petição final"`
	paginaT1  = "tasks_9101_0.json"
)

// O que o importador transforma (corte, status e pessoa sem par, pai que vem depois, dependência, relação) não vira
// mudança falsa.
func TestReimportarSemMudancaNaoGravaNada(t *testing.T) {
	it := novaImportacaoTeste(t)
	comEquipe(t, it)
	it.s.Trocar(paginaT1, tituloT1, `"name":"`+strings.Repeat("Petição ", 200)+`"`)
	it.s.Trocar(paginaT1, `"id":"p8001_ea","status":"em análise"`, `"id":"sem-par","status":"de fora"`)
	it.s.Trocar(paginaT1, `"parent":null,"top_level_parent":null`, `"parent":"t3","top_level_parent":"t3"`)
	it.rodarAteOFim(t)
	if it.contar(t, `SELECT count(*) FROM tarefas f JOIN tarefas p ON p.tenant_id = f.tenant_id AND p.id = f.tarefa_pai_id
		WHERE f.tenant_id = $1 AND (f.chave_origem, p.chave_origem) IN (('t1', 't3'), ('t1a', 't1'))`) != 2 {
		t.Fatal("a fase de ligações não acertou o pai")
	}
	antes, hist, corte := it.estruturaNoBanco(t), it.historico(t), it.agora(t)
	for range 2 {
		it.completa(t)
	}
	if n := contarSQL(t, it.pool, `SELECT count(*) FROM tarefas WHERE tenant_id = $1 AND atualizada_em > $2`, it.e.tenant, corte); n != 0 {
		t.Fatalf("%d tarefas regravadas sem mudança", n)
	}
	ts, _, err := it.s.Cliente(clickupteste.Token).Tarefas(t.Context(), clickupteste.ListaID, 0, time.Time{}, false)
	if err != nil {
		t.Fatal(err)
	}
	ms, err := (&execucao{tenant: it.e.tenant}).mudancasDasTarefas(t.Context(), it.q, ts)
	if err != nil || len(ms) != 2 || len(ms["t1"].ClickUp)+len(ms["t1"].NM)+len(ms["t1a"].ClickUp)+len(ms["t1a"].NM) != 0 {
		t.Fatalf("mudanças = %+v (%v), quer t1 e t1a sem nenhuma", ms, err)
	}
	if it.historico(t) != hist || it.estruturaNoBanco(t) != antes || len(it.conflitos(t)) != 0 {
		t.Fatalf("reler gravou: histórico %d → %d, conflitos %+v", hist, it.historico(t), it.conflitos(t))
	}
}

func (it *importacaoTeste) agora(t *testing.T) time.Time {
	t.Helper()
	var em time.Time
	if err := it.pool.QueryRow(t.Context(), `SELECT clock_timestamp()`).Scan(&em); err != nil {
		t.Fatal(err)
	}
	return em
}

// A apagada no NM (ou com a lista na lixeira) não volta; se o ClickUp mexeu nela, é conflito.
func TestApagadaNoNMNaoVolta(t *testing.T) {
	for nome, apagar := range map[string]string{
		"apagada":          `DELETE FROM tarefas` + daT1,
		"lista na lixeira": `UPDATE listas SET apagado_em = now() WHERE tenant_id = $1 AND id = (SELECT lista_id FROM tarefas` + daT1 + `)`,
	} {
		t.Run(nome, func(t *testing.T) {
			it := mudancaTeste{}.importar(t)
			it.executar(t, apagar)
			antes := it.estruturaNoBanco(t)
			r := it.completa(t)
			if it.estruturaNoBanco(t) != antes || len(it.conflitos(t)) != 0 || r.impede {
				t.Fatalf("a apagada mexeu no NM: %v → %v, conflitos %+v, falhas %+v", antes, it.estruturaNoBanco(t), it.conflitos(t), r.Falhas)
			}
			it.s.Trocar(paginaT1, tituloT1, tituloT1B)
			it.s.Trocar("comments_t1.json", `{"comments":[`, comentarioNovo)
			it.completa(t)
			c := it.conflitos(t)["t1"].campo(campoTitulo)
			if it.estruturaNoBanco(t) != antes || c == nil || c.NoNM != "" || c.NoClickUp != "Petição revista" {
				t.Fatalf("conflito da apagada = %+v, estrutura %v → %v", c, antes, it.estruturaNoBanco(t))
			}
		})
	}
}

const comentarioNovo = `{"comments":[{"id":"c9","comment_text":"Chegou o laudo","comment":[],
	"user":{"id":101,"username":"Ana Souza","email":"ana@escritorio.test"},"date":"1730700000000"},`

// Com conflito aberto o comentário novo entra; o editado no NM fica e o apagado não volta.
func TestConversaDaTarefaEmConflito(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.editarNoNM(t, "t1", "Do NM")
	it.executar(t, `UPDATE tarefas_comentarios SET texto = 'Editado no NM', editado_em = now() WHERE tenant_id = $1
		AND id = (SELECT id_interno FROM importacoes_mapa WHERE tenant_id = $1 AND tipo = 'comentario' AND id_externo = 'c1')`)
	it.executar(t, `DELETE FROM tarefas_comentarios WHERE tenant_id = $1
		AND id = (SELECT id_interno FROM importacoes_mapa WHERE tenant_id = $1 AND tipo = 'comentario' AND id_externo = 'c2')`)
	antes := it.estruturaNoBanco(t)[8]
	it.s.Trocar(paginaT1, tituloT1, tituloT1B)
	it.s.Trocar("comments_t1.json", `{"comments":[`, comentarioNovo)
	it.completa(t)
	if len(it.conflitos(t)) != 1 || it.estruturaNoBanco(t)[8] != antes+1 ||
		it.contar(t, `SELECT count(*) FROM tarefas_comentarios WHERE tenant_id = $1 AND texto = 'Editado no NM'`) != 1 ||
		it.contar(t, `SELECT count(*) FROM tarefas_comentarios WHERE tenant_id = $1 AND texto LIKE 'Chegou o laudo%'`) != 1 {
		t.Fatalf("comentários %d → %d com %d conflitos", antes, it.estruturaNoBanco(t)[8], len(it.conflitos(t)))
	}
}

// A dependência e a relação desfeitas no NM não voltam.
func TestLigacaoDesfeitaNoNMNaoVolta(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	soma := `SELECT (SELECT count(*) FROM tarefas_dependencias WHERE tenant_id = $1) + (SELECT count(*) FROM tarefas_relacoes WHERE tenant_id = $1)`
	if it.contar(t, soma) == 0 {
		t.Fatal("as fixtures deviam ligar tarefas")
	}
	it.executar(t, `DELETE FROM tarefas_dependencias WHERE tenant_id = $1`)
	it.executar(t, `DELETE FROM tarefas_relacoes WHERE tenant_id = $1`)
	it.completa(t)
	if n := it.contar(t, soma); n != 0 {
		t.Fatalf("%d ligações voltaram", n)
	}
}

// A edição que está aberta quando a importação chega não se perde: a importação espera e a vê como mudança do NM.
func TestEdicaoNoMeioDaImportacaoNaoSePerde(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.s.Trocar(paginaT1, tituloT1, tituloT1B)
	it.retomarImportacao(t, true)
	it.rodarPrevia(t)
	it.confirmar(t)
	tx, err := it.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	var pid int32
	if err := tx.QueryRow(t.Context(), `UPDATE tarefas SET descricao = 'No meio'`+daT1+` RETURNING pg_backend_pid()`, it.e.tenant).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	fim := make(chan error, 1)
	go func() { fim <- it.rodar(t, 1) }()
	esperando := false
	for prazo := time.Now().Add(20 * time.Second); !esperando && time.Now().Before(prazo); time.Sleep(20 * time.Millisecond) {
		if err := it.pool.QueryRow(t.Context(), `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE $1 = ANY(pg_blocking_pids(pid)))`, pid).Scan(&esperando); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := <-fim; err != nil || !esperando {
		t.Fatalf("importação = %v, esperou a edição = %v", err, esperando)
	}
	if c := it.conflitos(t)["t1"].campo(campoTitulo); it.nomeDa(t, "t1") != "No meio" || c == nil || c.NoNM != "No meio" {
		t.Fatalf("t1 = %q, conflito %+v; quer a edição guardada", it.nomeDa(t, "t1"), c)
	}
}

// Importada antes da 0245: a editada por pessoa depois da importação é conflito, a outra atualiza e ganha a base.
func TestImportadaSemBase(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.executar(t, `DELETE FROM importacoes_bases WHERE tenant_id = $1`)
	it.editarNoNM(t, "t1", "Do NM 1")
	it.executar(t, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, fonte)
		SELECT tenant_id, id, 'descricao', '"a"', '"b"', 'pessoa' FROM tarefas`+daT1)
	it.s.Trocar("tasks_9102_0.json", `"name":"Triagem de novo contato"`, `"name":"Triagem revista"`)
	it.completa(t)
	if c := it.conflitos(t); len(c) != 1 || c["t1"].campo(campoTitulo) == nil || it.nomeDa(t, "t1") != "Do NM 1" || it.nomeDa(t, "t4") != "Triagem revista" {
		t.Fatalf("conflitos %+v, t4 = %q", c, it.nomeDa(t, "t4"))
	}
	if n := it.contar(t, `SELECT count(*) FROM importacoes_bases WHERE tenant_id = $1`); n != 4 {
		t.Fatalf("bases = %d, quer as 4 sem conflito", n)
	}
}

// Resolver não toca na tarefa e a rodada seguinte não repete; mudança nova no ClickUp atualiza, e nos dois conflita.
func TestResolverConflito(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.editarNoNM(t, "t1", "Do NM")
	it.s.Trocar(paginaT1, tituloT1, tituloT1B)
	it.completa(t)
	c := it.conflitos(t)["t1"]
	it.completa(t)
	if de := it.conflitos(t)["t1"]; !c.id.Valid || de.id != c.id {
		t.Fatalf("o conflito aberto devia ser um só: %v e %v", c.id, de.id)
	}
	im := Importacoes{Banco: it.pool}
	for range 2 {
		if err := im.resolverConflito(t.Context(), gestorDe(it.e), c.id); err != nil {
			t.Fatal(err)
		}
	}
	it.completa(t)
	if len(it.conflitos(t)) != 0 || it.nomeDa(t, "t1") != "Do NM" {
		t.Fatalf("depois de resolver: %+v e t1 = %q", it.conflitos(t), it.nomeDa(t, "t1"))
	}
	if contarSQL(t, it.pool, `SELECT count(*) FROM importacoes_conflitos WHERE tenant_id = $1 AND resolvido_por = $2`, it.e.tenant, it.e.usuario) != 1 {
		t.Fatal("o conflito não guardou quem resolveu")
	}
	it.s.Trocar(paginaT1, tituloT1B, tituloT1C)
	it.completa(t)
	if it.nomeDa(t, "t1") != "Petição final" || len(it.conflitos(t)) != 0 {
		t.Fatalf("mudança nova só no ClickUp: t1 = %q", it.nomeDa(t, "t1"))
	}
	it.editarNoNM(t, "t1", "Do NM 2")
	it.s.Trocar(paginaT1, tituloT1C, tituloT1B)
	it.completa(t)
	if novo := it.conflitos(t)["t1"]; !novo.id.Valid || novo.id == c.id {
		t.Fatal("mudança nova nos dois lados devia abrir outro conflito")
	}
}

// O conflito fecha sozinho quando um dos lados volta ao que era.
func TestConflitoFechaSozinho(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.editarNoNM(t, "t1", "Do NM")
	it.s.Trocar(paginaT1, tituloT1, tituloT1B)
	it.completa(t)
	it.s.Trocar(paginaT1, tituloT1B, tituloT1)
	it.completa(t)
	if len(it.conflitos(t)) != 0 || it.nomeDa(t, "t1") != "Do NM" {
		t.Fatalf("o ClickUp voltou: %+v e t1 = %q", it.conflitos(t), it.nomeDa(t, "t1"))
	}
	it.s.Trocar(paginaT1, tituloT1, tituloT1C)
	it.completa(t)
	it.editarNoNM(t, "t1", "Petição inicial — Silva")
	it.completa(t)
	if len(it.conflitos(t)) != 0 || it.nomeDa(t, "t1") != "Petição final" {
		t.Fatalf("o NM voltou: %+v e t1 = %q", it.conflitos(t), it.nomeDa(t, "t1"))
	}
}

func TestRotasConflitosImportacao(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	ri := novasRotasImportacao(t, sessoesFalsas{"gestor": gestorDe(a), "atendente": atendenteNovo(t, pool, a), "gestorB": gestorDe(b)})
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `WITH i AS (INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome, estado)
		VALUES ($1, 'clickup', $2, 'W', 'na_fila') RETURNING tenant_id, id)
		INSERT INTO importacoes_conflitos (tenant_id, importacao_id, fonte, id_externo, tarefa_id, campos, origem)
		SELECT tenant_id, id, 'clickup', 't1', uuidv7(), '[{"campo":"titulo","noNm":"","noClickUp":"Do ClickUp"}]',
			'{"titulo":"abc","_titulo":"Do ClickUp"}' FROM i RETURNING id`, a.tenant, clickupteste.WorkspaceID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	const lista = "/v1/clicknm/importacoes/conflitos"
	resolver := lista + "/" + id.String() + "/resolver"
	for _, p := range []struct {
		quem, metodo, caminho string
		quero                 int
	}{
		{"ninguem", http.MethodGet, lista, 401}, {"ninguem", http.MethodPost, resolver, 401},
		{"atendente", http.MethodGet, lista, 403}, {"atendente", http.MethodPost, resolver, 403},
		{"gestorB", http.MethodPost, resolver, 404}, {"gestor", http.MethodPost, lista + "/abc/resolver", 404},
		{"gestor", http.MethodPost, lista + "/0194d6a0-0000-7000-8000-000000000009/resolver", 404},
	} {
		if st, c := ri.pedir(t, p.quem, p.metodo, p.caminho, ""); st != p.quero {
			t.Fatalf("%s %s %s = %d %s, quer %d", p.quem, p.metodo, p.caminho, st, c, p.quero)
		}
	}
	if _, c := ri.pedir(t, "gestorB", http.MethodGet, lista, ""); c != "{\"itens\":[],\"total\":0}\n" {
		t.Fatalf("outro escritório vê %s", c)
	}
	st, c := ri.pedir(t, "gestor", http.MethodGet, lista, "")
	for _, trecho := range []string{`"total":1`, `"titulo":"Do ClickUp"`, `"apagadaNoNm":true`, `"url":"https://app.clickup.com/t/t1"`, `"noClickUp":"Do ClickUp"`} {
		if st != http.StatusOK || !strings.Contains(c, trecho) {
			t.Fatalf("lista = %d %s, sem %s", st, c, trecho)
		}
	}
	for range 2 {
		if st, c := ri.pedir(t, "gestor", http.MethodPost, resolver, ""); st != http.StatusNoContent {
			t.Fatalf("resolver = %d %s", st, c)
		}
	}
	if _, c := ri.pedir(t, "gestor", http.MethodGet, lista, ""); !strings.Contains(c, `"total":0`) {
		t.Fatalf("depois de resolver: %s", c)
	}
}
