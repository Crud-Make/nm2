package main

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// escritorioDoAcervo cria o escritório com as tarefas importadas do ClickUp (ID → nome, gravado em tarefas.descricao
// como a importação faz) e uma fonte ativa com os trechos dados ([conteúdo, tarefa_id]). Devolve o tenant e o id de
// cada tarefa no NM.
func escritorioDoAcervo(t *testing.T, pool *pgxpool.Pool, importadas map[string]string, trechos ...[2]string) (pgtype.UUID, map[string]string) {
	t.Helper()
	ctx := t.Context()
	var tenant, usuario, importacao, fonte, versao pgtype.UUID
	if err := pool.QueryRow(ctx, `WITH tn AS (INSERT INTO tenants (nome) VALUES ('acervo') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, uuidv7()::text || '@x.com', 'u', 'admin', 'h' FROM tn RETURNING tenant_id, id`).Scan(&tenant, &usuario); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO importacoes (tenant_id, fonte, workspace_id, workspace_nome)
		VALUES ($1, 'clickup', 'w', 'w') RETURNING id`, tenant).Scan(&importacao); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for externo, nome := range importadas {
		var id string
		if err := pool.QueryRow(ctx, `WITH ta AS (INSERT INTO tarefas (tenant_id, descricao, origem) VALUES ($1, $2, 'pessoa') RETURNING id)
			INSERT INTO importacoes_mapa (tenant_id, fonte, tipo, id_externo, id_interno, importacao_id)
			SELECT $1, 'clickup', 'tarefa', $3, ta.id, $4 FROM ta RETURNING id_interno::text`, tenant, nome, externo, importacao).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids[externo] = id
	}
	// O original traz os corpos dos trechos: a conferência por fonte sai limpa e só o título acusa.
	if err := pool.QueryRow(ctx, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, criada_por)
		VALUES ($1, 'Drive · espacos/12/006.md', 'documento', 'corpo parte 2', 'h', $2) RETURNING id`, tenant, usuario).Scan(&fonte); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO versoes_conhecimento (tenant_id, fonte_id, numero, modelo_embedding, hash_conteudo)
		VALUES ($1, $2, 1, 'm', 'h') RETURNING id`, tenant, fonte).Scan(&versao); err != nil {
		t.Fatal(err)
	}
	for i, tr := range trechos {
		if _, err := pool.Exec(ctx, `INSERT INTO trechos_conhecimento (tenant_id, versao_id, fonte_id, posicao, conteudo, embedding, tarefa_id)
			VALUES ($1, $2, $3, $4, $5, array_fill(0.1::real, ARRAY[1536])::vector, nullif($6::text, ''))`,
			tenant, versao, fonte, i, tr[0], tr[1]); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE fontes_conhecimento SET versao_ativa_id = $2, estado = 'pronta' WHERE tenant_id = $1 AND id = $3`,
		tenant, versao, fonte); err != nil {
		t.Fatal(err)
	}
	return tenant, ids
}

// Spec 091, 2ª rodada: o título do cabeçalho é conferido com o da tarefa importada (o JSON do ClickUp); a formatação do
// Markdown não acusa, o título de outra tarefa acusa, a tarefa sem importação é contada, e só no escritório dela.
func TestConferirTitulos_ContraATarefaImportada(t *testing.T) {
	pool := testebanco.Pool(t)
	a, _ := escritorioDoAcervo(t, pool, map[string]string{"86adx58y4": "Pedir documentos", "86akgu78y": "Segunda tarefa"},
		[2]string{"[Tarefa 86adx58y4] **Pedir documentos** (86adx58y4)\nLista: Cliente\ncorpo", "86adx58y4"},
		[2]string{"[Tarefa 86adx58y4] **Pedir documentos** (86adx58y4)\nLista: Cliente\nparte 2", "86adx58y4"},
		[2]string{"[Tarefa 86akgu78y] Outra coisa\ncorpo", "86akgu78y"},
		[2]string{"[Tarefa x1y2z3w45] Sem importação\ncorpo", "x1y2z3w45"})
	b, _ := escritorioDoAcervo(t, pool, map[string]string{"86akgu78y": "Outra coisa"})
	c, ps, err := conferirTitulos(t.Context(), pool, a)
	if err != nil {
		t.Fatal(err)
	}
	if c != (conhecimento.ConferenciaDeTitulos{Conferidos: 2, Diferentes: 1, SemTarefaNoNM: 1}) || len(ps) != 1 {
		t.Fatalf("conferência = %+v, problemas = %+v", c, ps)
	}
	quero := conhecimento.ProblemaFragmento{Fonte: "Drive · espacos/12/006.md", Parte: 3, Tarefa: "86akgu78y",
		Tipo: conhecimento.ProblemaTituloDiferente, TituloEsperado: "Segunda tarefa", TituloNoTrecho: "Outra coisa"}
	if p := ps[0]; p.Fonte != quero.Fonte || p.Parte != quero.Parte || p.Tarefa != quero.Tarefa || p.Tipo != quero.Tipo ||
		p.TituloEsperado != quero.TituloEsperado || p.TituloNoTrecho != quero.TituloNoTrecho {
		t.Fatalf("problema = %+v", p)
	}
	if c, ps, err := conferirTitulos(t.Context(), pool, b); err != nil || c != (conhecimento.ConferenciaDeTitulos{}) || len(ps) != 0 {
		t.Fatalf("outro escritório: %+v %+v %v", c, ps, err)
	}
}

// O raio-X traz a tarefa do NM com o link da tela de tarefas e o titulo_diferente; sem importação, sem tarefaLigadaNoNM.
func TestRaioXDaTarefa_TarefaNoNMETitulo(t *testing.T) {
	pool := testebanco.Pool(t)
	a, ids := escritorioDoAcervo(t, pool, map[string]string{"86akgu78y": "Segunda tarefa"},
		[2]string{"[Tarefa 86akgu78y] Outra coisa\ncorpo", "86akgu78y"},
		[2]string{"[Tarefa x1y2z3w45] Sem importação\ncorpo", "x1y2z3w45"})
	base, err := conhecimento.New(pool, nil, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	x, err := raioXDaTarefa(t.Context(), pool, base, a, "86akgu78y")
	if err != nil {
		t.Fatal(err)
	}
	if x.TarefaNoNM == nil || *x.TarefaNoNM != (tarefaLigadaNoNM{ID: ids["86akgu78y"], Titulo: "Segunda tarefa", Link: "/tarefas?aberto=" + ids["86akgu78y"]}) {
		t.Fatalf("tarefa no NM = %+v", x.TarefaNoNM)
	}
	if len(x.Problemas) != 1 || x.Problemas[0].Tipo != conhecimento.ProblemaTituloDiferente || x.Problemas[0].TituloNoTrecho != "Outra coisa" {
		t.Fatalf("problemas = %+v", x.Problemas)
	}
	solta, err := raioXDaTarefa(t.Context(), pool, base, a, "x1y2z3w45")
	if err != nil || solta.TarefaNoNM != nil || len(solta.Trechos) != 1 || len(solta.Problemas) != 0 {
		t.Fatalf("tarefa sem importação = %+v %v", solta, err)
	}
	conferirRelatorioComTituloDiferente(t, pool, base, a)
}

// conferirRelatorioComTituloDiferente: a fonte passou limpa na conferência por fonte (só o aviso de refragmentar) e o
// título diferente a tira de fontesOk.
func conferirRelatorioComTituloDiferente(t *testing.T, pool *pgxpool.Pool, base *conhecimento.Servico, tenant pgtype.UUID) {
	t.Helper()
	v, err := relatorioDeValidacao(t.Context(), pool, base, tenant, "")
	if err != nil {
		t.Fatal(err)
	}
	if v.FontesConferidas != 1 || len(v.Fontes) != 1 || v.Titulos.Diferentes != 1 || v.Titulos.SemTarefaNoNM != 1 || v.FontesOK != 0 ||
		v.Problemas[conhecimento.ProblemaTituloDiferente] != 1 || v.Fontes[0].Problemas[conhecimento.ProblemaTituloDiferente] != 1 ||
		len(v.Problemas) != 2 || v.Problemas[conhecimento.AvisoRefragmentar] != 1 {
		t.Fatalf("validação = %+v", v)
	}
}

func TestTituloComparavel_FormatacaoNaoAcusa(t *testing.T) {
	iguais := [][2]string{
		{"**Pedir documentos** (86adx58y4)", "Pedir documentos"},
		{"[Pedir documentos](https://app.clickup.com/t/86adx58y4)", "Pedir documentos"},
		{"Pedir documentos — **ID:** `86adx58y4`", "Pedir  documentos"},
		{"Pedir documentos [86adx58y4]", "pedir DOCUMENTOS"},
		{"Processo_123 *urgente*", "Processo_123 *urgente*"},
		{strings.Repeat("a", 200), strings.Repeat("a", 230)}, // cabeçalho cortado em 200 caracteres
	}
	for _, c := range iguais {
		if !mesmoTitulo(c[0], c[1], "86adx58y4") {
			t.Errorf("%q x %q: acusou diferença", c[0], c[1])
		}
	}
	for _, c := range [][2]string{{"Outra coisa", "Segunda tarefa"}, {"Pedir documentos 86akgu78y", "Pedir documentos"}} {
		if mesmoTitulo(c[0], c[1], "86adx58y4") {
			t.Errorf("%q x %q: não acusou", c[0], c[1])
		}
	}
	if got := tituloComparavel("Revisão (17tkhj545cb) — ID: 17tkhj545cb", "17tkhj545cb"); got != "revisão" {
		t.Errorf("tituloComparavel = %q", got)
	}
}
