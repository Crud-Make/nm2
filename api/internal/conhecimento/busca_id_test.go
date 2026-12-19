package conhecimento

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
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

// Sem trecho daquela tarefa, volta o que cita o ID, marcado como menção; ID fictício volta vazio; tarefas diferentes
// com o mesmo corpo não se fundem.
func TestBuscar_PorIDMencaoFicticioEIsolamentoPorTarefa(t *testing.T) {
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
	if _, err := b.pool.Exec(ctx, `UPDATE trechos_conhecimento SET conteudo = conteudo || E'\nVer m1n2b3v45.'
		WHERE tenant_id = $1 AND tarefa_id = '17tkhj545cb'`, tenant); err != nil {
		t.Fatal(err)
	}
	r, err = b.s.Buscar(ctx, tenant, "", "e a m1n2b3v45?", 5, true)
	if err != nil || len(r.Itens) != 1 || !r.Itens[0].Mencao || tarefaDoTrecho(r.Itens[0].Conteudo) != "17tkhj545cb" {
		t.Fatalf("menção: %+v (%v)", r.Itens, err)
	}
	r, err = b.s.Buscar(ctx, tenant, "", "e a z0z0z0z0z?", 5, false)
	if err != nil || r.Itens == nil || len(r.Itens) != 0 || r.MelhorNota != nil {
		t.Fatalf("ID fictício: %+v melhor %v (%v)", r.Itens, r.MelhorNota, err)
	}
}

// Isolamento: outro escritório não vê a tarefa; o atendimento só vê a fonte vinculada e nunca a interna.
func TestBuscar_PorIDTenantEAgenteExterno(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	drive := b.indexada(t, b.a, "Drive · espacos/12/006.md", tipoDocumento, tarefaEVizinha)
	f, err := b.s.criar(ctx, b.a, "Notas internas", tipoDocumento, strings.Replace(mesmaTarefaEmOutraFonte, "março", "abril", 1), true)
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
	if r, err := b.s.Buscar(ctx, b.b.TenantID, "", "86adx58y4", 5, true); err != nil || len(r.Itens) != 0 {
		t.Fatalf("outro escritório achou a tarefa: %+v %v", r.Itens, err)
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
