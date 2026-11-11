package tarefa

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-A2, item 9, contra o Postgres: duplicar com e sem tarefas e salvar e aplicar o template de estrutura.

func TestDuplicarEspacoCopiaTudoENuncaPadrao(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a := novaArvoreCheia(t, pool, c)
	if _, err := db.New(pool).CriarCampo(ctx, db.CriarCampoParams{TenantID: c.tenant, Nome: "Processo", Tipo: tipoCampoTexto,
		Config: []byte(`{}`), PastaID: a.pasta}); err != nil {
		t.Fatal(err)
	}
	if _, err := AjustarFuncoes(ctx, pool, c.quem(), noLista, a.lista, map[string]bool{"tags": false}); err != nil {
		t.Fatal(err)
	}
	filha := naEntrada(t, pool, c, db.CriarTarefaParams{})
	if _, err := pool.Exec(ctx, `UPDATE tarefas SET tarefa_pai_id = $2, lista_id = $3 WHERE id = $1`, filha, a.tarefa, a.lista); err != nil {
		t.Fatal(err)
	}
	r, err := DuplicarNo(ctx, pool, c.quem(), noEspaco, a.espaco, PedidoDuplicarNo{ComTarefas: ptr(true)}, pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	e := r.(EspacoClickNM)
	if e.Nome != "Jurídico (cópia)" || e.Padrao || len(e.Pastas) != 1 || len(e.Pastas[0].Listas) != 1 || e.Pastas[0].Listas[0].Entrada {
		t.Fatalf("cópia do espaço: %+v", e)
	}
	lista := uuidDe(t, e.Pastas[0].Listas[0].ID)
	if st, err := VerStatus(ctx, pool, c.quem(), noEspaco, uuidDe(t, e.ID)); err != nil || len(st.Itens) != 3 {
		t.Fatalf("status do espaço copiados: %+v %v", st, err)
	}
	if v, _ := VerFuncoes(ctx, pool, c.quem(), noLista, lista); funcao(t, v, "tags").Ligada || funcao(t, v, "tags").Herdada {
		t.Fatal("as funções próprias da lista vão junto")
	}
	conferirCopia(t, pool, c, a, e, lista)
}

func conferirCopia(t *testing.T, pool *pgxpool.Pool, c clicknm, a arvoreCheia, e EspacoClickNM, lista pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	var campos, tarefas, filhas int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM campos WHERE pasta_id = $1),
		(SELECT count(*) FROM tarefas WHERE lista_id = $2 AND tarefa_pai_id IS NULL),
		(SELECT count(*) FROM tarefas WHERE lista_id = $2 AND tarefa_pai_id IS NOT NULL)`,
		uuidDe(t, e.Pastas[0].ID), lista).Scan(&campos, &tarefas, &filhas); err != nil {
		t.Fatal(err)
	}
	if campos != 1 || tarefas != 1 || filhas != 1 {
		t.Fatalf("campos %d, tarefas %d, subtarefas %d na cópia: quer 1, 1, 1", campos, tarefas, filhas)
	}
	sem, err := DuplicarNo(ctx, pool, c.quem(), noLista, a.lista, PedidoDuplicarNo{Nome: ptr("Outra"), ComTarefas: ptr(false)}, pgtype.UUID{})
	if l := sem.(ListaClickNM); err != nil || l.Nome != "Outra" || l.Abertas != 0 || l.PastaID != a.pasta.String() {
		t.Fatalf("duplicar lista sem tarefas, na mesma pasta: %+v %v", sem, err)
	}
	if _, err := DuplicarNo(ctx, pool, novoClickNM(t, pool).quem(), noEspaco, a.espaco, PedidoDuplicarNo{ComTarefas: ptr(false)}, pgtype.UUID{}); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("o B não duplica o A: %v", err)
	}
}

func TestTemplateDeEstruturaSalvaEAplica(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a := novaArvoreCheia(t, pool, c)
	chave := pgtype.UUID{Bytes: [16]byte{9}, Valid: true}
	m, err := SalvarComoTemplate(ctx, pool, c.quem(), noPasta, a.pasta, "Casos padrão", chave)
	if err != nil || m.Tipo != noPasta {
		t.Fatalf("salvar: %+v %v", m, err)
	}
	if de, err := SalvarComoTemplate(ctx, pool, c.quem(), noPasta, a.pasta, "Casos padrão", chave); err != nil || de.ID != m.ID {
		t.Fatalf("a mesma chave devolve o já salvo: %+v %v", de, err)
	}
	if _, err := SalvarComoTemplate(ctx, pool, c.quem(), noLista, a.lista, "casos PADRÃO", pgtype.UUID{}); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("nome repetido = 422: %v", err)
	}
	if ms, err := ListarModelosEstrutura(ctx, pool, c.tenant, noLista); err != nil || len(ms) != 0 {
		t.Fatalf("filtro por tipo: %+v %v", ms, err)
	}
	p, err := CriarPasta(ctx, pool, c.quem(), c.espaco, corpoPasta{Nome: ptr("Nova"), ModeloEstruturaID: ptr(m.ID)})
	if err != nil || len(p.Listas) != 1 || p.Listas[0].Nome != "Abertos" || !p.StatusProprios || p.Listas[0].Abertas != 0 {
		t.Fatalf("pasta do template (status materializados, sem tarefas): %+v %v", p, err)
	}
	if _, err := CriarLista(ctx, pool, c.quem(), c.espaco, pgtype.UUID{}, corpoLista{Nome: ptr("X"), ModeloEstruturaID: ptr(m.ID)}); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("template de outro tipo = 422: %v", err)
	}
	b := novoClickNM(t, pool)
	if _, err := CriarPasta(ctx, pool, b.quem(), b.espaco, corpoPasta{Nome: ptr("Y"), ModeloEstruturaID: ptr(m.ID)}); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("o B não usa o template do A: %v", err)
	}
}
