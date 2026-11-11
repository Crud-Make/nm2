package tarefa

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-A1, casos de uso da hierarquia contra o Postgres.

func gestorDe(e escritorio) sessao.Identidade {
	return sessao.Identidade{TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Gestor}
}

func atendenteNovo(t *testing.T, pool *pgxpool.Pool, e escritorio) sessao.Identidade {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'a' || uuidv7() || '@teste.br', 'Bia', 'atendente', 'x') RETURNING id`, e.tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return sessao.Identidade{TenantID: e.tenant, UsuarioID: id, Papel: sessao.Atendente}
}

func ptr[T any](v T) *T { return &v }

func ehRegra(err error, status int) bool {
	e, ok := errors.AsType[*ErrRegraClickNM](err)
	return ok && e.Status == status
}

func TestPrimeiraExecucaoDuasVezes(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	sem := criar(t, db.New(pool), e, db.CriarTarefaParams{})
	for range 2 {
		es, err := Arvore(t.Context(), pool, gestorDe(e), false)
		if err != nil {
			t.Fatal(err)
		}
		if len(es) != 1 || !es[0].Padrao || es[0].Nome != "Equipe" || len(es[0].Listas) != 1 || !es[0].Listas[0].Entrada {
			t.Fatalf("árvore = %+v, quer um espaço padrão com a Entrada", es)
		}
		if es[0].Listas[0].Abertas != 1 {
			t.Fatalf("abertas = %d, quer a tarefa sem lista na Entrada", es[0].Listas[0].Abertas)
		}
	}
	var lista pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT lista_id FROM tarefas WHERE id = $1`, sem.ID).Scan(&lista); err != nil || !lista.Valid {
		t.Fatalf("tarefa sem lista ficou fora da Entrada: %v %v", lista, err)
	}
}

func TestTarefaCriadaPela045CaiNaEntrada(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	es, err := Arvore(t.Context(), pool, gestorDe(e), false)
	if err != nil {
		t.Fatal(err)
	}
	quem := sessao.Identidade{TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Admin}
	tf, err := Criar(t.Context(), pool, Donos{}, quem, Nova{Descricao: "Ligar", Prioridade: "media"})
	if err != nil {
		t.Fatal(err)
	}
	var lista pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT lista_id FROM tarefas WHERE id = $1::uuid`, tf.ID).Scan(&lista); err != nil {
		t.Fatal(err)
	}
	if lista.String() != es[0].Listas[0].ID {
		t.Fatalf("lista = %v, quer a Entrada %s", lista, es[0].Listas[0].ID)
	}
}

func TestEspacoPrivadoE404ParaNaoMembro(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	gestor := gestorDe(e)
	esp, err := CriarEspaco(t.Context(), pool, gestor, corpoEspaco{Nome: ptr("Sócios"), Cor: ptr("#112233"), Privado: ptr(true)})
	if err != nil {
		t.Fatal(err)
	}
	if len(esp.Membros) != 1 || esp.Membros[0] != e.usuario.String() || len(esp.Listas) != 0 {
		t.Fatalf("espaço = %+v, quer o criador como membro", esp)
	}
	var id pgtype.UUID
	_ = id.Scan(esp.ID)
	lista, err := CriarLista(t.Context(), pool, gestor, id, pgtype.UUID{}, corpoLista{Nome: ptr("Sigilo")})
	if err != nil {
		t.Fatal(err)
	}
	var lid pgtype.UUID
	_ = lid.Scan(lista.ID)
	fora := atendenteNovo(t, pool, e)
	es, err := Arvore(t.Context(), pool, fora, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range es {
		if x.ID == esp.ID {
			t.Fatal("não membro viu o espaço privado na árvore")
		}
	}
	if _, err := TarefasDaListaClickNM(t.Context(), pool, fora, lid, false, 1); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("lista do privado para não membro: %v, quer 404", err)
	}
	if _, err := TarefasDaListaClickNM(t.Context(), pool, gestor, lid, false, 1); err != nil {
		t.Fatalf("gestor deve ver: %v", err)
	}
}

func TestListaComPastaDeOutroEspacoE422(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	g := gestorDe(e)
	a, err := CriarEspaco(t.Context(), pool, g, corpoEspaco{Nome: ptr("A"), Cor: ptr("#111111"), Privado: ptr(false)})
	if err != nil {
		t.Fatal(err)
	}
	b, err := CriarEspaco(t.Context(), pool, g, corpoEspaco{Nome: ptr("B"), Cor: ptr("#222222"), Privado: ptr(false)})
	if err != nil {
		t.Fatal(err)
	}
	var ia, ib pgtype.UUID
	_, _ = ia.Scan(a.ID), ib.Scan(b.ID)
	p, err := CriarPasta(t.Context(), pool, g, ib, corpoPasta{Nome: ptr("Pasta de B")})
	if err != nil {
		t.Fatal(err)
	}
	var ip pgtype.UUID
	_ = ip.Scan(p.ID)
	if _, err := CriarLista(t.Context(), pool, g, ia, ip, corpoLista{Nome: ptr("X")}); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("pasta de outro espaço: %v, quer 422", err)
	}
}

func TestOrdemEPosicao(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	g := gestorDe(e)
	var ids []pgtype.UUID
	for _, n := range []string{"Um", "Dois", "Três"} {
		x, err := CriarEspaco(t.Context(), pool, g, corpoEspaco{Nome: ptr(n), Cor: ptr("#333333"), Privado: ptr(false)})
		if err != nil {
			t.Fatal(err)
		}
		var id pgtype.UUID
		_ = id.Scan(x.ID)
		ids = append(ids, id)
	}
	if _, err := EditarEspaco(t.Context(), pool, g, ids[2], corpoEspaco{Posicao: &Posicao{}}); err != nil {
		t.Fatal(err)
	}
	if _, err := EditarEspaco(t.Context(), pool, g, ids[0], corpoEspaco{Posicao: &Posicao{DepoisDeID: ptr(ids[1].String())}}); err != nil {
		t.Fatal(err)
	}
	es, err := montarArvore(t.Context(), db.New(pool), g, pgtype.UUID{}, false)
	if err != nil {
		t.Fatal(err)
	}
	var nomes []string
	for _, x := range es {
		nomes = append(nomes, x.Nome)
	}
	if len(nomes) != 3 || nomes[0] != "Três" || nomes[1] != "Dois" || nomes[2] != "Um" {
		t.Fatalf("ordem = %v, quer Três, Dois, Um", nomes)
	}
	p, err := CriarPasta(t.Context(), pool, g, ids[0], corpoPasta{Nome: ptr("P")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EditarEspaco(t.Context(), pool, g, ids[1], corpoEspaco{Posicao: &Posicao{DepoisDeID: ptr(p.ID)}}); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("depoisDeId de outro nível: %v, quer 422", err)
	}
}

func TestHierarquiaIsolaTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	esB, err := Arvore(t.Context(), pool, gestorDe(b), false)
	if err != nil {
		t.Fatal(err)
	}
	var espB, listaB pgtype.UUID
	_, _ = espB.Scan(esB[0].ID), listaB.Scan(esB[0].Listas[0].ID)
	ga := gestorDe(a)
	if _, err := EditarEspaco(t.Context(), pool, ga, espB, corpoEspaco{Nome: ptr("x")}); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("A editou espaço de B: %v", err)
	}
	if _, err := CriarPasta(t.Context(), pool, ga, espB, corpoPasta{Nome: ptr("x")}); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("A criou pasta em B: %v", err)
	}
	if _, err := TarefasDaListaClickNM(t.Context(), pool, ga, listaB, false, 1); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("A leu lista de B: %v", err)
	}
	if _, err := EditarLista(t.Context(), pool, ga, listaB, corpoLista{Nome: ptr("x")}); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("A editou lista de B: %v", err)
	}
}
