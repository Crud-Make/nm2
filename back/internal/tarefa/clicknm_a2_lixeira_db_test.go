package tarefa

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-A2, arquivar, apagar, lixeira e o job contra o Postgres.

func temNaArvore(t *testing.T, es []EspacoClickNM, id pgtype.UUID) bool {
	t.Helper()
	for _, e := range es {
		if e.ID == id.String() {
			return true
		}
		for _, p := range e.Pastas {
			if p.ID == id.String() {
				return true
			}
			for _, l := range p.Listas {
				if l.ID == id.String() {
					return true
				}
			}
		}
	}
	return false
}

func TestArquivarEscondeDaArvoreEPadraoNaoArquiva(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a := novaArvoreCheia(t, pool, c)
	r, err := ArquivarNo(ctx, pool, c.quem(), noPasta, a.pasta, true)
	if err != nil || r.ArquivadoEm == nil {
		t.Fatalf("arquivar: %+v %v", r, err)
	}
	if de, err := ArquivarNo(ctx, pool, c.quem(), noPasta, a.pasta, true); err != nil || !de.ArquivadoEm.Equal(*r.ArquivadoEm) {
		t.Fatalf("repetir dá o mesmo resultado: %+v %v", de, err)
	}
	es, _ := Arvore(ctx, pool, c.quem(), false)
	if temNaArvore(t, es, a.pasta) || temNaArvore(t, es, a.lista) {
		t.Fatal("a árvore padrão não desce na pasta arquivada")
	}
	es, _ = Arvore(ctx, pool, c.quem(), true)
	if !temNaArvore(t, es, a.pasta) || !temNaArvore(t, es, a.lista) {
		t.Fatal("incluirArquivados traz de volta")
	}
	if _, err := VerStatus(ctx, pool, c.quem(), noLista, a.lista); err != nil {
		t.Fatalf("quem tem o link continua vendo a lista: %v", err)
	}
	if _, err := ArquivarNo(ctx, pool, c.quem(), noPasta, a.pasta, false); err != nil {
		t.Fatal(err)
	}
	if es, _ = Arvore(ctx, pool, c.quem(), false); !temNaArvore(t, es, a.lista) {
		t.Fatal("desarquivar volta para a árvore")
	}
	if _, err := ArquivarNo(ctx, pool, c.quem(), noEspaco, c.espaco, true); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("espaço padrão não arquiva: %v", err)
	}
	b := novoClickNM(t, pool)
	if _, err := ArquivarNo(ctx, pool, b.quem(), noPasta, a.pasta, true); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("o B não arquiva o A: %v", err)
	}
}

func TestApagarPedeConfirmarERestauraJunto(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a := novaArvoreCheia(t, pool, c)
	err := ApagarNo(ctx, pool, c.quem(), noEspaco, a.espaco, false)
	if e, ok := errors.AsType[*ErrNoComConteudo](err); !ok || e.Pastas != 1 || e.Listas != 1 || e.Tarefas != 1 {
		t.Fatalf("com conteúdo sem confirmar = 409 com a contagem: %v", err)
	}
	conferirApagarProtegidos(t, pool, c, a)
	if err := ApagarNo(ctx, pool, c.quem(), noEspaco, a.espaco, true); err != nil {
		t.Fatal(err)
	}
	if err := ApagarNo(ctx, pool, c.quem(), noEspaco, a.espaco, true); err != nil {
		t.Fatalf("repetir na lixeira não falha: %v", err)
	}
	conferirLixeiraERestaurar(t, pool, c, a)
}

func conferirApagarProtegidos(t *testing.T, pool *pgxpool.Pool, c clicknm, a arvoreCheia) {
	t.Helper()
	ctx := t.Context()
	if err := ApagarNo(ctx, pool, c.quem(), noEspaco, c.espaco, true); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("espaço padrão = 422: %v", err)
	}
	if err := ApagarNo(ctx, pool, c.quem(), noLista, c.lista, true); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("Entrada = 422: %v", err)
	}
	b := novoClickNM(t, pool)
	if err := ApagarNo(ctx, pool, b.quem(), noEspaco, a.espaco, true); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("o B não apaga o A: %v", err)
	}
}

func conferirLixeiraERestaurar(t *testing.T, pool *pgxpool.Pool, c clicknm, a arvoreCheia) {
	t.Helper()
	ctx := t.Context()
	if es, _ := Arvore(ctx, pool, c.quem(), true); temNaArvore(t, es, a.espaco) {
		t.Fatal("o apagado nunca vem na árvore")
	}
	if _, err := VerFuncoes(ctx, pool, c.quem(), noLista, a.lista); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("a lista que apagou junto é 404 nas funções: %v", err)
	}
	itens, err := ListarLixeira(ctx, pool, c.tenant, time.Now())
	if err != nil || len(itens) != 1 || itens[0].Tipo != noEspaco || itens[0].DiasRestantes != diasNaLixeira {
		t.Fatalf("a lixeira mostra só o espaço (o de dentro volta com ele): %+v %v", itens, err)
	}
	if outra, _ := ListarLixeira(ctx, pool, novoClickNM(t, pool).tenant, time.Now()); len(outra) != 0 {
		t.Fatalf("o B não vê a lixeira do A: %+v", outra)
	}
	if _, err := RestaurarNo(ctx, pool, c.quem(), noEspaco, a.espaco); err != nil {
		t.Fatal(err)
	}
	if es, _ := Arvore(ctx, pool, c.quem(), false); !temNaArvore(t, es, a.lista) {
		t.Fatal("restaurar devolve o que apagou junto")
	}
}

func TestPurgarLixeiraDepoisDe30DiasEIdempotente(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a := novaArvoreCheia(t, pool, c)
	if err := ApagarNo(ctx, pool, c.quem(), noPasta, a.pasta, true); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{`UPDATE pastas SET apagado_em = now() - interval '31 days' WHERE id = $1`,
		`UPDATE listas SET apagado_em = now() - interval '31 days' WHERE pasta_id = $1`} {
		if _, err := pool.Exec(ctx, sql, a.pasta); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := RestaurarNo(ctx, pool, c.quem(), noPasta, a.pasta); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("restaurar depois dos 30 dias = 404: %v", err)
	}
	if itens, _ := ListarLixeira(ctx, pool, c.tenant, time.Now()); len(itens) != 0 {
		t.Fatalf("passou dos 30 dias, sai da lixeira: %+v", itens)
	}
	n, err := PurgarLixeira(ctx, pool, time.Now())
	if err != nil || n < 2 {
		t.Fatalf("purgar: %d %v", n, err)
	}
	var restam int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM pastas WHERE id = $1) + (SELECT count(*) FROM tarefas WHERE id = $2)`,
		a.pasta, a.tarefa).Scan(&restam); err != nil || restam != 0 {
		t.Fatalf("a pasta e a tarefa saíram de verdade: %d %v", restam, err)
	}
	if n, err := PurgarLixeira(ctx, pool, time.Now()); err != nil || n != 0 {
		t.Fatalf("rodar de novo não acha nada: %d %v", n, err)
	}
	if _, err := VerStatus(ctx, pool, c.quem(), noEspaco, a.espaco); err != nil {
		t.Fatalf("o espaço fora da lixeira fica: %v", err)
	}
}

func TestCampoDeNoArquivadoSaiDoAcrescentadoEDoGerenciador(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx, q := t.Context(), db.New(pool)
	c := novoClickNM(t, pool)
	a := novaArvoreCheia(t, pool, c)
	campo, err := q.CriarCampo(ctx, db.CriarCampoParams{TenantID: c.tenant, Nome: "Vara", Tipo: tipoCampoTexto, Config: []byte(`{}`), PastaID: a.pasta})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.AdicionarCampoNaLista(ctx, db.AdicionarCampoNaListaParams{TenantID: c.tenant, CampoID: campo.ID, ListaID: c.lista}); err != nil {
		t.Fatal(err)
	}
	conta := func(lista pgtype.UUID) (naLista, noGerenciador int) {
		em, err := q.CamposEmVigorDaLista(ctx, db.CamposEmVigorDaListaParams{TenantID: c.tenant, ListaID: lista})
		if err != nil {
			t.Fatal(err)
		}
		todos, err := q.ListarCampos(ctx, db.ListarCamposParams{TenantID: c.tenant})
		if err != nil {
			t.Fatal(err)
		}
		return len(em), len(todos)
	}
	if n, g := conta(c.lista); n != 1 || g != 1 {
		t.Fatalf("antes: %d na Entrada, %d no gerenciador", n, g)
	}
	if _, err := ArquivarNo(ctx, pool, c.quem(), noPasta, a.pasta, true); err != nil {
		t.Fatal(err)
	}
	if n, g := conta(c.lista); n != 0 || g != 0 {
		t.Fatalf("pasta arquivada: o acrescentado sai (%d) e o gerenciador também (%d)", n, g)
	}
	if n, _ := conta(a.lista); n != 1 {
		t.Fatalf("a lista da própria pasta arquivada segue com o campo: %d", n)
	}
}
