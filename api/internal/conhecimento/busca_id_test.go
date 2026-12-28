package conhecimento

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
)

// tarefaEVizinha: X (86adx58y4) e a vizinha Y (17tkhj545cb), ambas sobre honorários (o falso dá cosseno 1 entre elas).
const tarefaEVizinha = "# Espaço 12\n\n### Aposentadoria da Maria\n- **ID:** 86adx58y4\nHonorários combinados com a Maria em março.\n\n" +
	"### Revisão do João\n- **ID:** 17tkhj545cb\nHonorários do João a combinar.\n"

// mesmaTarefaEmOutraFonte é a X de novo, com outro preâmbulo, outros espaços e maiúsculas: o corpo normalizado é o mesmo.
const mesmaTarefaEmOutraFonte = "# Exportação do ClickUp\n\n###  Aposentadoria da MARIA\n- **ID:**  86adx58y4\n" +
	"Honorários  combinados com a MARIA em março.\n"

// Spec 091, 2ª rodada, itens 1 e 2: o ID da pergunta vai pelo tarefa_id, sem embedding; a vizinha que termina com o ID
// e o que é parecido em significado não voltam; o mesmo conteúdo em duas fontes volta uma vez.
func TestBuscar_PorIDSoATarefaSemEmbeddingSemRepetir(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	b.indexada(t, b.a, "Drive · espacos/12/006.md", tipoDocumento, tarefaEVizinha)
	clickup := b.indexada(t, b.a, "ClickUp · export.md", tipoDocumento, mesmaTarefaEmOutraFonte)
	b.indexada(t, b.a, "Contrato", tipoDocumento, "Honorários seguem a tabela da OAB.")
	b.indexada(t, b.b, "Do B", tipoDocumento, tarefaEVizinha)
	// A parte da vizinha Y termina com o ID de X, como o fragmentador antigo gravava.
	if _, err := b.pool.Exec(ctx, `UPDATE trechos_conhecimento SET conteudo = conteudo || E'\nID: 86adx58y4'
		WHERE tenant_id = $1 AND tarefa_id = '17tkhj545cb'`, tenant); err != nil {
		t.Fatal(err)
	}
	antes := b.falso.chamadas.Load()
	r, err := b.s.Buscar(ctx, tenant, "", "o que diz a 86adx58y4 sobre honorários?", 5, false)
	if err != nil {
		t.Fatal(err)
	}
	if depois := b.falso.chamadas.Load(); depois != antes {
		t.Fatalf("o modo ID chamou o embedder: %d -> %d", antes, depois)
	}
	if len(r.Itens) != 1 || r.Itens[0].Fonte != "ClickUp · export.md" || r.Itens[0].Nota != 1 || r.Itens[0].Mencao ||
		r.MelhorNota == nil || *r.MelhorNota != 1 {
		t.Fatalf("itens = %+v melhor = %v", r.Itens, r.MelhorNota)
	}
	conferirTarefaGravada(t, b, tenant, r.Itens, "86adx58y4")
	var fontes []pgtype.UUID
	if err := b.pool.QueryRow(ctx, `SELECT fonte_ids FROM consultas_conhecimento WHERE tenant_id = $1`, tenant).Scan(&fontes); err != nil ||
		len(fontes) != 1 || fontes[0] != clickup {
		t.Fatalf("consulta gravada com fontes %v, quero a do trecho que voltou (%v)", fontes, err)
	}
}

// conferirTarefaGravada lê no banco o tarefa_id de cada trecho devolvido: todos têm de ser da tarefa pedida.
func conferirTarefaGravada(t *testing.T, b base, tenant pgtype.UUID, itens []Trecho, tarefa string) {
	t.Helper()
	for _, i := range itens {
		var gravada string
		if err := b.pool.QueryRow(t.Context(), `SELECT DISTINCT coalesce(tarefa_id, '') FROM trechos_conhecimento
			WHERE tenant_id = $1 AND conteudo = $2`, tenant, i.Conteudo).Scan(&gravada); err != nil || gravada != tarefa {
			t.Fatalf("trecho devolvido com tarefa_id %q, quero %q (%v): %q", gravada, tarefa, err, i.Conteudo)
		}
	}
}

// Tarefas diferentes com o mesmo corpo não se fundem: as duas voltam, na ordem dos IDs da pergunta.
func TestBuscar_PorIDTarefasComMesmoCorpoNaoSeFundem(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	b.indexada(t, b.a, "Drive · espacos/12/006.md", tipoDocumento, tarefaEVizinha+"\n### Recurso\n- **ID:** x1y2z3w45\nRecurso.\n")
	if _, err := b.pool.Exec(ctx, `UPDATE trechos_conhecimento SET conteudo = '[Tarefa ' || tarefa_id || E'] Título\nMesmo corpo.'
		WHERE tenant_id = $1 AND tarefa_id IN ('86adx58y4', 'x1y2z3w45')`, tenant); err != nil {
		t.Fatal(err)
	}
	r, err := b.s.Buscar(ctx, tenant, "", "86adx58y4 e x1y2z3w45", 5, true)
	if err != nil || len(r.Itens) != 2 || tarefaDoTrecho(r.Itens[0].Conteudo) != "86adx58y4" ||
		tarefaDoTrecho(r.Itens[1].Conteudo) != "x1y2z3w45" {
		t.Fatalf("tarefas com o mesmo corpo: %+v (%v)", r.Itens, err)
	}
}

// Termo com formato de ID sem trecho próprio ("covid19") não é tratado como tarefa: a busca volta à híbrida e chama o
// embedder; o ID que tem trecho segue sem embedder. O falso sem chave prova qual caminho rodou.
func TestBuscar_TermoSemTarefaChamaOEmbedder(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	b.indexada(t, b.a, "Drive · espacos/12/006.md", tipoDocumento, tarefaEVizinha)
	b.indexada(t, b.a, "Atendimentos", tipoDocumento, "Pacientes com covid19 pedem auxílio-doença.")
	b.falso.err = embedding.ErrSemChave
	antes := b.falso.chamadas.Load()
	if r, err := b.s.Buscar(ctx, tenant, "", "86adx58y4", 5, true); err != nil || len(r.Itens) != 1 || b.falso.chamadas.Load() != antes {
		t.Fatalf("ID com trecho: %+v (%v), chamadas %d -> %d", r.Itens, err, antes, b.falso.chamadas.Load())
	}
	// Sem chave, a híbrida cai na busca por palavra: a menção segue no topo, sem nota medida (spec 022, cenário 20).
	r, err := b.s.Buscar(ctx, tenant, "", "quem teve covid19?", 5, true)
	if err != nil || b.falso.chamadas.Load() != antes+1 || !r.SoPorPalavra || len(r.Itens) != 1 || !r.Itens[0].Mencao ||
		r.Itens[0].Nota != 0 || r.MelhorNota != nil {
		t.Fatalf("covid19 não foi para a híbrida: %+v (%v), chamadas %d -> %d", r, err, antes, b.falso.chamadas.Load())
	}
}

// Caminho híbrido do termo sem tarefa: a menção vem no topo, marcada, e o resto é a híbrida; ID fictício sem menção
// volta só a híbrida. Precisa do pgvector com hnsw.iterative_scan (0.8, o do CI).
func TestBuscar_TermoSemTarefaHibridaComMencaoNoTopo(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	b.indexada(t, b.a, "Contrato", tipoDocumento, "Honorários seguem a tabela da OAB.")
	b.indexada(t, b.a, "Atendimentos", tipoDocumento, "Pacientes com covid19 pedem auxílio-doença.")
	r, err := b.s.Buscar(ctx, tenant, "", "honorários de quem teve covid19", 5, true)
	if err != nil || len(r.Itens) != 2 || !r.Itens[0].Mencao || !strings.Contains(r.Itens[0].Conteudo, "covid19") ||
		r.Itens[1].Mencao || r.Itens[1].Fonte != "Contrato" {
		t.Fatalf("menção no topo e híbrida depois: %+v (%v)", r.Itens, err)
	}
	r, err = b.s.Buscar(ctx, tenant, "", "honorários da z0z0z0z0z", 5, true)
	if err != nil || len(r.Itens) != 1 || r.Itens[0].Mencao || r.Itens[0].Fonte != "Contrato" {
		t.Fatalf("ID fictício: %+v (%v)", r.Itens, err)
	}
}

// Isolamento: outro escritório não vê a tarefa; o atendimento só vê a fonte vinculada e nunca a interna.
func TestBuscar_PorIDTenantEAgenteExterno(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	drive := b.indexada(t, b.a, "Drive · espacos/12/006.md", tipoDocumento, tarefaEVizinha)
	f, err := b.s.criar(ctx, b.a, "Notas internas", tipoDocumento, strings.Replace(mesmaTarefaEmOutraFonte, "março", "abril", 1), true, false)
	if err != nil {
		t.Fatal(err)
	}
	var interno pgtype.UUID
	if err := interno.Scan(f.ID); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Indexar(ctx, tenant, interno); err != nil {
		t.Fatal(err)
	}
	b.indexada(t, b.b, "Do B", tipoDocumento, "### Tarefa do B\n- **ID:** k5j4h3g21\nSó do B.\n")
	if r, err := b.s.Buscar(ctx, b.b.TenantID, "", "86adx58y4 e k5j4h3g21", 5, true); err != nil || len(r.Itens) != 1 ||
		tarefaDoTrecho(r.Itens[0].Conteudo) != "k5j4h3g21" {
		t.Fatalf("outro escritório achou a tarefa do A: %+v %v", r.Itens, err)
	}
	if r, err := b.s.Buscar(ctx, tenant, "", "86adx58y4", 5, true); err != nil || len(r.Itens) != 2 {
		t.Fatalf("a equipe vê a tarefa nas duas fontes: %+v %v", r.Itens, err)
	}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, agente.PapelAtendimento, []pgtype.UUID{drive}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.pool.Exec(ctx, `INSERT INTO fontes_agente (tenant_id, agente_id, fonte_id)
		SELECT $1, id, $2 FROM agentes WHERE tenant_id = $1 AND papel = 'atendimento'`, tenant, interno); err != nil {
		t.Fatal(err)
	}
	r, err := b.s.Buscar(ctx, tenant, agente.PapelAtendimento, "86adx58y4", 5, true)
	if err != nil || len(r.Itens) != 1 || r.Itens[0].Fonte != "Drive · espacos/12/006.md" {
		t.Fatalf("atendimento: %+v %v", r.Itens, err)
	}
}
