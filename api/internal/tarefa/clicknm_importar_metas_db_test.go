package tarefa

import (
	"errors"
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// Spec 055-H, "Importação do ClickUp": a fase metas contra o ClickUp falso. O g1 (solto) tem a Ana e a Carla (sem par)
// de donas e os alvos number, currency, boolean, automatic (t1, t2 e t9, que não existe) e list (9101); o g2, na pasta
// gf1 e privado, tem o Bruno (sem par), uma meta de reduzir, um percentage e um automatic só com a t9 (falha).

type alvoImportado struct {
	externo, tipo, unidade, inicio, alvo, atual string
	feito                                       bool
	daLista                                     bool
	tarefas                                     int
}

func (it *importacaoTeste) alvosImportados(t *testing.T) []alvoImportado {
	t.Helper()
	linhas, err := it.pool.Query(t.Context(), `SELECT m.id_externo, a.tipo, coalesce(a.unidade, ''), coalesce(a.inicio::text, ''),
		coalesce(a.alvo::text, ''), coalesce(a.atual::text, ''), coalesce(a.feito, false), a.lista_id IS NOT NULL,
		(SELECT count(*) FROM metas_alvos_tarefas x WHERE x.tenant_id = a.tenant_id AND x.alvo_id = a.id)
		FROM metas_alvos a JOIN importacoes_mapa m ON m.tenant_id = a.tenant_id AND m.id_interno = a.id AND m.tipo = 'meta_alvo'
		WHERE a.tenant_id = $1 ORDER BY m.id_externo`, it.e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	var r []alvoImportado
	for linhas.Next() {
		var x alvoImportado
		if err := linhas.Scan(&x.externo, &x.tipo, &x.unidade, &x.inicio, &x.alvo, &x.atual, &x.feito, &x.daLista, &x.tarefas); err != nil {
			t.Fatal(err)
		}
		r = append(r, x)
	}
	if err := linhas.Err(); err != nil {
		t.Fatal(err)
	}
	return r
}

func conferirMetas(t *testing.T, it *importacaoTeste) {
	t.Helper()
	const meta = `(SELECT id_interno FROM importacoes_mapa WHERE tenant_id = $1 AND tipo = 'meta' AND id_externo = '`
	if n := it.contar(t, `SELECT count(*) FROM metas WHERE tenant_id = $1 AND id = `+meta+`g1') AND pasta_id IS NULL
		AND nome = 'Faturamento 2026' AND cor = '#32a852' AND prazo = '2026-12-31' AND NOT privada AND numero > 0
		AND arquivada_em IS NULL`); n != 1 {
		t.Fatal("g1 não entrou solta, sem arquivar, com a cor em minúsculas e o prazo de 31/12/2026")
	}
	if n := it.contar(t, `SELECT count(*) FROM metas m JOIN metas_pastas p ON p.tenant_id = m.tenant_id AND p.id = m.pasta_id
		WHERE m.tenant_id = $1 AND m.id = `+meta+`g2') AND p.nome = 'Operação' AND m.privada AND m.prazo IS NULL
		AND m.arquivada_em IS NOT NULL`); n != 1 {
		t.Fatal("g2 não entrou privada, sem prazo, arquivada, na pasta Operação")
	}
	if n := it.contar(t, `SELECT count(*) FROM metas_donos WHERE tenant_id = $1`); n != 1 {
		t.Fatalf("donos = %d, quer só a Ana (Carla e Bruno sem par)", n)
	}
	if n := it.contar(t, `SELECT count(*) FROM metas_donos WHERE tenant_id = $1 AND meta_id = `+meta+`g1')
		AND usuario_id = (SELECT id FROM usuarios WHERE tenant_id = $1 AND email = 'ana@escritorio.test')`); n != 1 {
		t.Fatal("a Ana não ficou dona do g1")
	}
	quero := []alvoImportado{
		{externo: "kr1", tipo: alvoNumero, unidade: "processos", inicio: "0", alvo: "100", atual: "40"},
		{externo: "kr2", tipo: alvoMoeda, unidade: "USD", inicio: "0", alvo: "50000", atual: "10000"},
		{externo: "kr3", tipo: alvoSimNao, feito: true},
		{externo: "kr4", tipo: alvoTarefas, tarefas: 2},
		{externo: "kr5", tipo: alvoTarefas, daLista: true},
		{externo: "kr6", tipo: alvoNumero, unidade: "dias", inicio: "30", alvo: "10", atual: "20"},
		{externo: "kr7", tipo: alvoNumero, unidade: "%", inicio: "0", alvo: "100", atual: "80"},
	}
	if as := it.alvosImportados(t); !slices.Equal(as, quero) {
		t.Fatalf("alvos = %+v\nquer %+v", as, quero)
	}
}

func conferirRelatorioMetas(t *testing.T, r relatorioImportacao, novos bool) {
	t.Helper()
	for tipo, n := range map[string]int{tipoMapaMetaPasta: 1, tipoMapaMeta: 2, tipoMapaMetaAlvo: 7} {
		quero := contagemRelatorio{Importados: n}
		if !novos {
			quero = contagemRelatorio{Atualizados: n}
		}
		if c := r.Contagens[tipo]; c == nil || *c != quero {
			t.Fatalf("contagem de %s = %+v, quer %+v", tipo, c, quero)
		}
	}
	var falhas []string
	for _, f := range r.Falhas {
		if f.Tipo == tipoMapaMetaAlvo {
			falhas = append(falhas, f.IDExterno+": "+f.Motivo)
		}
	}
	if !slices.Equal(falhas, []string{"kr8: as tarefas e a lista do alvo não foram importadas"}) {
		t.Fatalf("falhas de alvo = %v, quer o kr8", falhas)
	}
}

func TestImportarMetasSemDuplicar(t *testing.T) {
	it := novaImportacaoTeste(t)
	anaNaEquipe(t, it)
	_, r := it.concluida(t)
	conferirMetas(t, it)
	conferirRelatorioMetas(t, r, true)
	numeros := it.contar(t, `SELECT sum(numero) FROM metas WHERE tenant_id = $1`)
	if n := it.contar(t, `SELECT count(*) FROM importacoes WHERE tenant_id = $1 AND cursor->>'fase' = 'fim'`); n != 1 {
		t.Fatal("o cursor não chegou ao fim depois das metas")
	}
	it.retomar(t)
	_, r = it.concluida(t)
	conferirMetas(t, it)
	conferirRelatorioMetas(t, r, false)
	for tabela, n := range map[string]int{"metas_pastas": 1, "metas": 2, "metas_alvos": 7, "metas_alvos_tarefas": 2} {
		if c := it.contar(t, `SELECT count(*) FROM `+tabela+` WHERE tenant_id = $1`); c != n {
			t.Fatalf("%s = %d na segunda rodada, quer %d", tabela, c, n)
		}
	}
	if it.contar(t, `SELECT sum(numero) FROM metas WHERE tenant_id = $1`) != numeros {
		t.Fatal("a segunda rodada trocou o número das metas")
	}
}

// O ClickUp recusando a lista de goals (plano sem metas) vai para o relatório e a importação conclui.
func TestImportarMetasRecusadasConclui(t *testing.T) {
	it := novaImportacaoTeste(t)
	anaNaEquipe(t, it)
	it.t.falharEm = "/goal"
	_, r := it.concluida(t)
	if !slices.ContainsFunc(r.Falhas, func(f falhaImportacao) bool { return f.Tipo == tipoMapaMeta && f.IDExterno == "9001" }) {
		t.Fatalf("falhas = %+v, quer a recusa das metas", r.Falhas)
	}
	if n := it.contar(t, `SELECT count(*) FROM metas WHERE tenant_id = $1`); n != 0 {
		t.Fatalf("metas = %d, quer nenhuma", n)
	}
}

// Retomada do cursor no meio da fase: com o g1 já gravado, só o g2 é lido de novo.
func TestImportarMetasRetomaDoCursor(t *testing.T) {
	it := novaImportacaoTeste(t)
	anaNaEquipe(t, it)
	it.concluida(t)
	it.retomar(t)
	if _, err := it.pool.Exec(t.Context(), `UPDATE importacoes SET cursor = '{"fase":"metas","pastas":true,"meta":"g1"}'
		WHERE tenant_id = $1 AND id = $2`, it.e.tenant, it.id); err != nil {
		t.Fatal(err)
	}
	it.pularPrevia(t)
	g1, g2 := it.t.pedidos("/goal/g1"), it.t.pedidos("/goal/g2")
	it.concluida(t)
	if it.t.pedidos("/goal/g1") != g1 || it.t.pedidos("/goal/g2") != g2+1 {
		t.Fatalf("pedidos ao g1 %d→%d e ao g2 %d→%d; quer só o g2 de novo", g1, it.t.pedidos("/goal/g1"), g2, it.t.pedidos("/goal/g2"))
	}
	conferirMetas(t, it)
}

// A gravação do goal falhando (token apagado no meio) não deixa o total dos alvos somado para a retentativa.
func TestImportarMetasFalhaNaoSomaOTotalDosAlvos(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoCenarioImportacao(t, pool, clickupteste.Novo(t))
	if _, err := pool.Exec(t.Context(), `UPDATE importacoes SET token_cifrado = NULL WHERE tenant_id = $1 AND id = $2`,
		c.tenant, c.importacao); err != nil {
		t.Fatal(err)
	}
	e := c.execucao(pool)
	e.cursor = cursorImportacao{Fase: faseMetas, Pastas: true}
	e.metas = &metasDoClickUp{ids: []string{"g1"}}
	for range 2 {
		if _, err := importarMetas(t.Context(), e); !errors.Is(err, errTokenApagado) {
			t.Fatalf("gravar sem token = %v, quer errTokenApagado", err)
		}
	}
	if n := e.contagem(tipoMapaMetaAlvo).Total; n != 0 {
		t.Fatalf("total dos alvos = %d depois de duas falhas, quer 0", n)
	}
}
