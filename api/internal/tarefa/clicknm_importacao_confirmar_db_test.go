package tarefa

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

const baseImportacoes = "/v1/clicknm/importacoes"

// criarPelaRota cria a importação do gestor e devolve o id.
func criarPelaRota(t *testing.T, ri rotasImportacao) string {
	t.Helper()
	st, c := ri.pedir(t, "gestor", http.MethodPost, baseImportacoes, `{"token": "`+clickupteste.Token+`", "workspaceId": "9001"}`)
	if st != http.StatusAccepted || !strings.Contains(c, `"fase":"previa"`) {
		t.Fatalf("criar = %d %s, quer começar pela prévia", st, c)
	}
	return campoDoCorpo(t, c, "id").(string)
}

func mudar(t *testing.T, pool *pgxpool.Pool, id, set string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `UPDATE importacoes SET `+set+` WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
}

func jobsDe(t *testing.T, pool *pgxpool.Pool, id string) (n int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE args::text LIKE '%' || $1 || '%'`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Spec 102, cenário 11: só o gestor, só a prévia pronta, uma vez, com token e sem outra ativa.
func TestRotaConfirmarImportacao(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	outroGestor := atendenteNovo(t, pool, a) // o limite é de 5 por minuto por pessoa
	outroGestor.Papel = sessao.Gestor
	ri := novasRotasImportacao(t, sessoesFalsas{"gestor": gestorDe(a), "gestor2": outroGestor, "atendente": atendenteNovo(t, pool, a), "gestorB": gestorDe(b)})
	id := criarPelaRota(t, ri)
	confirmar := func(quem string, quero int) string {
		t.Helper()
		st, c := ri.pedir(t, quem, http.MethodPost, baseImportacoes+"/"+id+"/confirmar", "")
		if st != quero {
			t.Fatalf("confirmar como %s = %d %s, quer %d", quem, st, c, quero)
		}
		return c
	}
	confirmar("ninguem", http.StatusUnauthorized)
	confirmar("atendente", http.StatusForbidden)
	confirmar("gestorB", http.StatusNotFound)
	confirmar("gestor", http.StatusConflict) // na fila da prévia
	const pronta = `estado = 'aguardando', previa = '{"itens":[],"gestoresSemAcesso":[],"feitaEm":"2026-12-28T00:00:00Z"}'`
	mudar(t, pool, id, pronta+`, cursor = '{"fase":"previa","pagina":3,"inteiras":["9101"]}', iniciada_em = now() - interval '1 hour'`)
	if st, c := ri.pedir(t, "gestor", http.MethodGet, baseImportacoes+"/"+id, ""); st != http.StatusOK || !strings.Contains(c, `"previa":{`) {
		t.Fatalf("ver = %d %s, quer a prévia", st, c)
	}
	jobs := jobsDe(t, pool, id)
	c := confirmar("gestor", http.StatusAccepted)
	if campoDoCorpo(t, c, "estado") != "na_fila" || !strings.Contains(c, `"fase":"estrutura"`) || jobsDe(t, pool, id) != jobs+1 {
		t.Fatalf("confirmar = %s e %d jobs, antes %d", c, jobsDe(t, pool, id), jobs)
	}
	confirmar("gestor", http.StatusAccepted) // repetir devolve a mesma
	if jobsDe(t, pool, id) != jobs+1 {
		t.Fatal("repetir pôs outro job na fila")
	}
	var cursor string
	var comecou bool
	if err := pool.QueryRow(t.Context(), `SELECT cursor::text, iniciada_em IS NOT NULL FROM importacoes WHERE id = $1`, id).Scan(&cursor, &comecou); err != nil ||
		cursor != `{"inteiras": ["9101"]}` || comecou {
		t.Fatalf("cursor = %s, iniciada %v, %v; quer só as inteiras e o marco no começo da gravação", cursor, comecou, err)
	}
	mudar(t, pool, id, `estado = 'concluida', concluida_em = now()`)
	confirmar("gestor", http.StatusConflict)

	mudar(t, pool, id, `estado = 'aguardando', concluida_em = NULL, confirmada_em = NULL`)
	outra := criarPelaRota(t, ri)
	confirmar("gestor2", http.StatusConflict) // há outra ativa
	mudar(t, pool, outra, `estado = 'falhou'`)
	mudar(t, pool, id, `token_cifrado = NULL`)
	if c := confirmar("gestor2", http.StatusUnprocessableEntity); campoDoCorpo(t, c, "detail") != "sem_token" {
		t.Fatalf("sem token = %s", c)
	}
	confirmarComOCadastrado(t, ri, a, id)
}

// Specs 100 (item 7) e 102 (cenário 11): vale a caixa do Caco que a pessoa vê ao confirmar; sem corpo, a gravada.
func TestRotaConfirmarImportacao_EscolhaDoCaco(t *testing.T) {
	pool := testebanco.Pool(t)
	ri := novasRotasImportacao(t, sessoesFalsas{"gestor": gestorDe(novoEscritorio(t, pool))})
	id := criarPelaRota(t, ri)
	const marcada = `estado = 'aguardando', confirmada_em = NULL, previa = '{}', indexar_no_caco = true`
	confirmar := func(corpo string, quero int) (indexa bool) {
		t.Helper()
		if st, c := ri.pedir(t, "gestor", http.MethodPost, baseImportacoes+"/"+id+"/confirmar", corpo); st != quero {
			t.Fatalf("confirmar com %q = %d %s, quer %d", corpo, st, c, quero)
		}
		if err := pool.QueryRow(t.Context(), `SELECT indexar_no_caco FROM importacoes WHERE id = $1`, id).Scan(&indexa); err != nil {
			t.Fatal(err)
		}
		return indexa
	}
	mudar(t, pool, id, marcada)
	if !confirmar("", http.StatusAccepted) {
		t.Fatal("sem corpo, mudou a escolha gravada")
	}
	mudar(t, pool, id, marcada)
	confirmar(`{"outro": 1}`, http.StatusBadRequest)
	if confirmar(`{"indexarNoCaco": false}`, http.StatusAccepted) {
		t.Fatal("desmarcada ao confirmar, os dados ainda iriam para a memória do Caco")
	}
	if confirmar(`{"indexarNoCaco": true}`, http.StatusAccepted) {
		t.Fatal("o clique repetido mudou a escolha da que já está gravando")
	}
}

// confirmarComOCadastrado: sem o token guardado vale o cadastrado pelo administrador, que passa a ser o da importação.
func confirmarComOCadastrado(t *testing.T, ri rotasImportacao, e escritorio, id string) {
	t.Helper()
	pool := testebanco.Pool(t)
	cifrado, err := cifraDeTeste(t).Cifrar([]byte(clickupteste.Token), e.tenant.Bytes[:])
	if err != nil {
		t.Fatal(err)
	}
	if err := db.New(pool).GravarConexaoClickUp(t.Context(), db.GravarConexaoClickUpParams{TenantID: e.tenant, TokenCifrado: cifrado,
		TokenFinal: "abcd", CadastradaPor: e.usuario}); err != nil {
		t.Fatal(err)
	}
	st, c := ri.pedir(t, "gestor2", http.MethodPost, baseImportacoes+"/"+id+"/confirmar", "")
	if st != http.StatusAccepted || campoDoCorpo(t, c, "temToken") != true || campoDoCorpo(t, c, "estado") != "na_fila" {
		t.Fatalf("confirmar com o cadastrado = %d %s", st, c)
	}
}

// Spec 102, cenário 19: a cobertura só vai no detalhe da concluída; o anexo grande, que é bloqueio e falha, conta uma vez, e a
// falha que não é item, ou de item que entrou, não conta. Outro escritório não lê nada.
func TestRotaCoberturaImportacao(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	ri := novasRotasImportacao(t, sessoesFalsas{"gestor": gestorDe(a), "gestorB": gestorDe(b)})
	id := criarPelaRota(t, ri)
	r := novoRelatorio()
	for _, f := range []falhaImportacao{{Tipo: "anexo", IDExterno: "a2"}, {Tipo: "anexo", IDExterno: "a3"}, {Tipo: "doc", IDExterno: "d1"},
		{Tipo: "campo", IDExterno: "c1", Motivo: motivoFormulaTexto}, {Tipo: "campo", IDExterno: "c2"}, {Tipo: "descricao", IDExterno: "t1"},
		{Tipo: "status", IDExterno: historicoRecusado, Nome: nomeDoHistorico}, {Tipo: "outra_lista", IDExterno: "t2"},
		{Tipo: "ligacao", IDExterno: "t1"}, {Tipo: "valor", IDExterno: "t1/c1"},
		{Tipo: "doc", IDExterno: docsForaDaMemoria, Motivo: fmt.Sprintf(motivoForaDaMemoria, 2)}} {
		r.falhou(f)
	}
	r.somarDocsRetidos(3)
	r.campoSemTipo(campoSemPar{Nome: "Aprovar", Tipo: "button"})
	relatorio, _ := json.Marshal(r)
	if _, err := db.New(pool).GravarRelatorioImportacao(t.Context(), db.GravarRelatorioImportacaoParams{TenantID: a.tenant, ID: mustUUID(id),
		Relatorio: relatorio}); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{`INSERT INTO importacoes_mapa (tenant_id, importacao_id, fonte, tipo, id_externo, id_interno)
		SELECT $1, $2, 'clickup', v.*, uuidv7() FROM (VALUES ('tarefa', 't1'), ('tarefa', 't2'), ('campo', 'c1'), ('anexo', 'a1'),
		('espaco_membro', '7001:x')) v`, `INSERT INTO importacoes_bloqueios (tenant_id, importacao_id, tipo, id_externo, motivo, espaco_externo, tarefas)
		SELECT $1, $2, v.* FROM (VALUES ('lista', '9102', 'privado', '7001', 4), ('tarefa', 't9', 'nao_verificado', '7001', 1),
		('anexo', 'a2', 'anexo_grande', '7001', 0)) v`} {
		if _, err := pool.Exec(t.Context(), sql, a.tenant, id); err != nil {
			t.Fatal(err)
		}
	}
	if st, c := ri.pedir(t, "gestor", http.MethodGet, baseImportacoes+"/"+id, ""); st != http.StatusOK || strings.Contains(c, "cobertura") {
		t.Fatalf("na fila = %d %s, quer sem cobertura", st, c)
	}
	mudar(t, pool, id, `estado = 'concluida', concluida_em = now()`)
	quero := `"cobertura":[{"tipo":"anexo","trazidos":1,"fora":2},{"tipo":"campo","trazidos":1,"fora":2},{"tipo":"doc","trazidos":0,"fora":4},` +
		`{"tipo":"lista","trazidos":0,"fora":1},{"tipo":"tarefa","trazidos":2,"fora":6}]`
	if st, c := ri.pedir(t, "gestor", http.MethodGet, baseImportacoes+"/"+id, ""); st != http.StatusOK || !strings.Contains(c, quero) {
		t.Errorf("concluída = %d %s, quer %s", st, c, quero)
	}
	if st, _ := ri.pedir(t, "gestorB", http.MethodGet, baseImportacoes+"/"+id, ""); st != http.StatusNotFound {
		t.Errorf("a do A para o B = %d, quer 404", st)
	}
	if cs, err := verCobertura(t.Context(), pool, b.tenant, mustUUID(id)); err != nil || len(cs) != 0 {
		t.Errorf("o B contou a do A: %+v (%v)", cs, err)
	}
}

// Com o job de verdade: o anexo de 101 MB conta uma vez, e a rodada que não relê a tarefa não tira o que a primeira trouxe.
func TestCoberturaSomaAsRodadas(t *testing.T) {
	it := novaImportacaoTeste(t)
	contar := func() map[string]coberturaImportacao {
		it.rodarAteOFim(t)
		cs, err := verCobertura(t.Context(), it.pool, it.e.tenant, it.id)
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]coberturaImportacao{}
		for _, c := range cs {
			m[c.Tipo] = c
		}
		return m
	}
	primeira := contar()
	if n := len(it.tarefasNoNM(t)); primeira["anexo"].Fora != 1 || primeira["campo"].Fora != 1 || primeira["doc"].Fora != 3 ||
		primeira["tarefa"] != (coberturaImportacao{"tarefa", int64(n), 0}) {
		t.Fatalf("primeira rodada = %+v, quer fora 1 anexo, o campo de botão e os 3 Docs retidos, e as %d tarefas", primeira, n)
	}
	it.retomar(t)
	segunda := contar()
	for tipo, c := range primeira {
		if segunda[tipo].Trazidos != c.Trazidos {
			t.Errorf("%s = %+v na segunda rodada, antes %+v", tipo, segunda[tipo], c)
		}
	}
}

func TestRotaBloqueiosImportacao(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	ri := novasRotasImportacao(t, sessoesFalsas{"gestor": gestorDe(a), "atendente": atendenteNovo(t, pool, a), "gestorB": gestorDe(b)})
	id := criarPelaRota(t, ri)
	for quem, quero := range map[string]int{"ninguem": http.StatusUnauthorized, "atendente": http.StatusForbidden, "gestorB": http.StatusNotFound} {
		if st, _ := ri.pedir(t, quem, http.MethodGet, baseImportacoes+"/"+id+"/bloqueios", ""); st != quero {
			t.Errorf("bloqueios como %s = %d, quer %d", quem, st, quero)
		}
	}
	ver := func() string {
		t.Helper()
		st, c := ri.pedir(t, "gestor", http.MethodGet, baseImportacoes+"/"+id+"/bloqueios", "")
		if st != http.StatusOK {
			t.Fatalf("bloqueios = %d %s", st, c)
		}
		return strings.TrimSpace(c)
	}
	if c := ver(); c != `{"itens":[],"total":0}` {
		t.Fatalf("sem bloqueio = %s", c)
	}
	mudar(t, pool, id, `cursor = '{"nomes":{"7001":"Jurídico"}}'`)
	inserir := `INSERT INTO importacoes_bloqueios (tenant_id, importacao_id, tipo, id_externo, motivo, espaco_externo, lista_externa, tarefas) `
	if _, err := pool.Exec(t.Context(), inserir+`SELECT $1, $2, v.* FROM (VALUES ('espaco', '7009', 'gestor_sem_acesso', '7009', NULL, 7),
		('pasta', '8001', 'privado', '7001', NULL, 4), ('lista', '9102', 'nao_verificado', '7001', '9102', 1),
		('tarefa', 't1', 'ficou_privado', '7001', '9101', 1), ('anexo', 'a2', 'anexo_grande', '7001', '9101', 0),
		('doc', 'd1-100', 'gestor_sem_acesso', '7009', NULL, 0)) v`, a.tenant, id); err != nil {
		t.Fatal(err)
	}
	c := ver()
	for _, quero := range []string{`"total":6`,
		`{"tipo":"doc","idExterno":"d1-100","motivo":"gestor_sem_acesso","espaco":"","tarefas":0,"url":"https://app.clickup.com/9001/v/dc/d1-100"}`,
		`{"tipo":"espaco","idExterno":"7009","motivo":"gestor_sem_acesso","espaco":"","tarefas":7,"url":"https://app.clickup.com/9001/v/s/7009"}`,
		`{"tipo":"pasta","idExterno":"8001","motivo":"privado","espaco":"Jurídico","tarefas":4,"url":"https://app.clickup.com/9001/v/f/8001"}`,
		`"url":"https://app.clickup.com/9001/v/l/li/9102"`, `"url":"https://app.clickup.com/t/t1"`} {
		if !strings.Contains(c, quero) {
			t.Errorf("bloqueios = %s; falta %s", c, quero)
		}
	}
	if _, err := pool.Exec(t.Context(), inserir+`SELECT $1, $2, 'tarefa', 'x' || n, 'privado', '7001', '9101', 0 FROM generate_series(1, 600) n`, a.tenant, id); err != nil {
		t.Fatal(err)
	}
	if c := ver(); !strings.Contains(c, `"total":606`) || strings.Count(c, `"idExterno"`) != 500 {
		t.Fatalf("com 606 bloqueios vieram %d", strings.Count(c, `"idExterno"`))
	}
}
