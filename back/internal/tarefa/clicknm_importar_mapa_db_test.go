package tarefa

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-K: importar duas vezes atualiza pelo mapa, nunca duplica; a linha apagada no NM volta; origem importacao.

func TestImportarPeloMapaNaoDuplica(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	imp, err := novaImportacao(t, q, c.tenant, pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	espaco := func(nome string) db.ImportarEspacoRow {
		t.Helper()
		r, err := q.ImportarEspaco(ctx, db.ImportarEspacoParams{TenantID: c.tenant, Fonte: "clickup", IDExterno: "e1",
			Nome: nome, Cor: "#123456", Ordem: "b", ImportacaoID: imp})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	primeira, segunda := espaco("ClickUp"), espaco("ClickUp renomeado")
	if !primeira.Criado || segunda.Criado || segunda.ID != primeira.ID {
		t.Fatalf("espaço importado duas vezes: %+v %+v", primeira, segunda)
	}
	if e, err := q.BuscarEspaco(ctx, db.BuscarEspacoParams{UsuarioID: c.usuario, TenantID: c.tenant, ID: primeira.ID}); err != nil || e.Nome != "ClickUp renomeado" {
		t.Fatalf("a segunda não atualizou: %q (%v)", e.Nome, err)
	}

	// Apagado no NM: volta, e o mapa aponta para o novo.
	if _, err := pool.Exec(ctx, `DELETE FROM espacos WHERE tenant_id = $1 AND id = $2`, c.tenant, primeira.ID); err != nil {
		t.Fatal(err)
	}
	terceira := espaco("ClickUp")
	m, err := q.MapaDosExternos(ctx, db.MapaDosExternosParams{TenantID: c.tenant, Fonte: "clickup", Tipo: "espaco",
		IdsExternos: []string{"e1", "nao-importado"}})
	if !terceira.Criado || terceira.ID == primeira.ID || err != nil || len(m) != 1 || m[0].IDInterno != terceira.ID {
		t.Fatalf("recriar o apagado: %+v, mapa %v (%v)", terceira, m, err)
	}

	importarTarefaDuasVezes(t, pool, c, imp)
}

func importarTarefaDuasVezes(t *testing.T, pool *pgxpool.Pool, c clicknm, imp pgtype.UUID) {
	t.Helper()
	q := db.New(pool)
	ctx := t.Context()
	status, err := q.PrimeiroStatusDoGrupo(ctx, db.PrimeiroStatusDoGrupoParams{TenantID: c.tenant, ListaID: c.lista, Grupo: "nao_iniciado"})
	if err != nil {
		t.Fatal(err)
	}
	tarefa := func(nome string) db.ImportarTarefaRow {
		t.Helper()
		r, err := q.ImportarTarefa(ctx, db.ImportarTarefaParams{TenantID: c.tenant, Fonte: "clickup", IDExterno: "t1",
			Descricao: nome, Motivo: "Importada do ClickUp", ListaID: c.lista, StatusID: status, Status: "pendente",
			Prioridade: "alta", Ordem: "a", ImportacaoID: imp})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	primeira, segunda := tarefa("Peticionar"), tarefa("Peticionar hoje")
	if !primeira.Criado || segunda.Criado || segunda.ID != primeira.ID {
		t.Fatalf("tarefa importada duas vezes: %+v %+v", primeira, segunda)
	}
	var origem, descricao string
	if err := pool.QueryRow(ctx, `SELECT origem, descricao FROM tarefas WHERE tenant_id = $1 AND id = $2`,
		c.tenant, primeira.ID).Scan(&origem, &descricao); err != nil || origem != "importacao" || descricao != "Peticionar hoje" {
		t.Fatalf("tarefa importada: %q %q (%v)", origem, descricao, err)
	}
	m, err := q.MapaDosExternos(ctx, db.MapaDosExternosParams{TenantID: c.tenant, Fonte: "clickup", Tipo: "tarefa", IdsExternos: []string{"t1"}})
	if err != nil || len(m) != 1 || m[0].IDInterno != primeira.ID {
		t.Fatalf("mapa da tarefa: %v (%v)", m, err)
	}
}

func TestOrigemImportacaoNoCheck(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	e := novoEscritorio(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo)
		VALUES ($1, 'T', 'importacao', 'abc', 'Importada do ClickUp')`, e.tenant); err != nil {
		t.Fatalf("origem importacao: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo)
		VALUES ($1, 'T', 'importacao_x', 'abd', 'x')`, e.tenant); !violou(err, "tarefas_origem_check") {
		t.Fatalf("origem fora da lista: %v, queria tarefas_origem_check", err)
	}
}

type importarRow struct {
	id     pgtype.UUID
	criado bool
}

// duasVezes roda a Importar* duas vezes: a primeira cria, a segunda atualiza a mesma linha.
func duasVezes(t *testing.T, nome string, importar func() (importarRow, error)) pgtype.UUID {
	t.Helper()
	primeira, err := importar()
	if err != nil {
		t.Fatalf("%s: %v", nome, err)
	}
	segunda, err := importar()
	if err != nil || !primeira.criado || segunda.criado || segunda.id != primeira.id {
		t.Fatalf("%s duas vezes: %+v %+v (%v)", nome, primeira, segunda, err)
	}
	return primeira.id
}

func TestImportarCadaTipoDuasVezes(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	imp, err := novaImportacao(t, q, c.tenant, pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	const f = "clickup"
	pasta := duasVezes(t, "pasta", func() (importarRow, error) {
		r, err := q.ImportarPasta(ctx, db.ImportarPastaParams{TenantID: c.tenant, Fonte: f, IDExterno: "p1", EspacoID: c.espaco,
			Nome: "Cível", Cor: "#123456", StatusProprios: true, Ordem: "b", ImportacaoID: imp})
		return importarRow{r.ID, r.Criado}, err
	})
	duasVezes(t, "lista", func() (importarRow, error) {
		r, err := q.ImportarLista(ctx, db.ImportarListaParams{TenantID: c.tenant, Fonte: f, IDExterno: "l1", EspacoID: c.espaco,
			PastaID: pasta, Nome: "Prazos", Cor: "#123456", Ordem: "b", ImportacaoID: imp})
		return importarRow{r.ID, r.Criado}, err
	})
	duasVezes(t, "campo", func() (importarRow, error) {
		r, err := q.ImportarCampo(ctx, db.ImportarCampoParams{TenantID: c.tenant, Fonte: f, IDExterno: "c1", Nome: "Valor",
			Tipo: "moeda", Config: []byte(`{}`), ListaID: c.lista, Ordem: "a", ImportacaoID: imp})
		return importarRow{r.ID, r.Criado}, err
	})
	duasVezes(t, "tag", func() (importarRow, error) {
		r, err := q.ImportarTag(ctx, db.ImportarTagParams{TenantID: c.tenant, Fonte: f, IDExterno: "g1", EspacoID: c.espaco,
			Nome: "Urgente", Cor: "#123456", Limite: 100, ImportacaoID: imp})
		return importarRow{r.ID, r.Criado}, err
	})
	duasVezes(t, "tipo", func() (importarRow, error) {
		r, err := q.ImportarTipoTarefa(ctx, db.ImportarTipoTarefaParams{TenantID: c.tenant, Fonte: f, IDExterno: "1001",
			Nome: "Petição", Limite: 20, ImportacaoID: imp})
		return importarRow{r.ID, r.Criado}, err
	})
	importarFilhosDaTarefa(t, q, c, imp)
}

func importarFilhosDaTarefa(t *testing.T, q *db.Queries, c clicknm, imp pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	const f = "clickup"
	tarefa := criar(t, q, c.escritorio, db.CriarTarefaParams{}).ID
	checklist := duasVezes(t, "checklist", func() (importarRow, error) {
		r, err := q.ImportarChecklist(ctx, db.ImportarChecklistParams{TenantID: c.tenant, Fonte: f, IDExterno: "k1",
			TarefaID: tarefa, Nome: "Documentos", Ordem: "a", ImportacaoID: imp})
		return importarRow{r.ID, r.Criado}, err
	})
	duasVezes(t, "item", func() (importarRow, error) {
		r, err := q.ImportarItemChecklist(ctx, db.ImportarItemChecklistParams{TenantID: c.tenant, Fonte: f, IDExterno: "i1",
			ChecklistID: checklist, Texto: "RG", Feito: true, Ordem: "a", ImportacaoID: imp})
		return importarRow{r.ID, r.Criado}, err
	})
	duasVezes(t, "comentário", func() (importarRow, error) {
		r, err := q.ImportarComentario(ctx, db.ImportarComentarioParams{TenantID: c.tenant, Fonte: f, IDExterno: "m1",
			TarefaID: tarefa, Texto: "Oi (do ClickUp: Ana)", CriadoEm: prazoEm(0), ImportacaoID: imp})
		return importarRow{r.ID, r.Criado}, err
	})
}
