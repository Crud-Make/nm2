package tarefa

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Correções do QA da 055-A2 (reprovação): a Entrada movida para dentro de uma pasta trava o apagar da pasta; o
// formulário público de uma lista apagada para de abrir pelo token; a contagem do 409 bate com herança de status
// misturada; arquivar/apagar/restaurar também dão 404 para quem não vê o espaço privado (não só as funções).

func TestApagarPastaComEntradaMovidaDa422(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	q := db.New(pool)
	pasta, err := q.CriarPasta(ctx, db.CriarPastaParams{TenantID: c.tenant, EspacoID: c.espaco, Nome: "Caixa", Ordem: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE listas SET pasta_id = $2 WHERE tenant_id = $1 AND id = $3`, c.tenant, pasta, c.lista); err != nil {
		t.Fatal(err)
	}
	if err := ApagarNo(ctx, pool, c.quem(), noPasta, pasta, true); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Fatalf("pasta com a Entrada dentro não apaga nem confirmando: %v", err)
	}
}

func TestFormularioDeListaApagadaNaoAbreMaisPeloToken(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a := novaArvoreCheia(t, pool, c)
	q := db.New(pool)
	token := tokenDeTeste()
	f, err := q.CriarFormulario(ctx, db.CriarFormularioParams{TenantID: c.tenant, ListaID: a.lista, Nome: "Pedido",
		Perguntas: []byte(`[]`), Config: []byte(`{}`), Token: token, CriadoPor: c.usuario})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.PublicarFormulario(ctx, db.PublicarFormularioParams{TenantID: c.tenant, ID: f.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := VerFormularioPublico(ctx, pool, token); err != nil {
		t.Fatalf("publicado e vivo abre: %v", err)
	}
	if err := ApagarNo(ctx, pool, c.quem(), noEspaco, a.espaco, true); err != nil {
		t.Fatal(err)
	}
	if _, err := VerFormularioPublico(ctx, pool, token); !errors.Is(err, ErrFormularioNaoEncontrado) {
		t.Fatalf("lista apagada pela cascata: queria ErrFormularioNaoEncontrado, veio %v", err)
	}
}

func TestContarConteudoComHerancaDeStatusMisturada(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	q := db.New(pool)
	pasta, err := q.CriarPasta(ctx, db.CriarPastaParams{TenantID: c.tenant, EspacoID: c.espaco, Nome: "Mista", Ordem: "b"})
	if err != nil {
		t.Fatal(err)
	}
	propria, err := q.CriarLista(ctx, db.CriarListaParams{TenantID: c.tenant, EspacoID: c.espaco, PastaID: pasta, Nome: "Própria", Ordem: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.EditarLista(ctx, db.EditarListaParams{TenantID: c.tenant, ID: propria,
		StatusProprios: pgtype.Bool{Bool: true, Valid: true}}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.GravarStatusDoDono(ctx, db.GravarStatusDoDonoParams{TenantID: c.tenant, ListaID: propria,
		Ids: []pgtype.UUID{{}}, Nomes: []string{"A fazer"}, Cores: []string{"#111111"}, Grupos: []string{"nao_iniciado"},
		Ordens: []int32{0}, Limites: []int32{0}}); err != nil {
		t.Fatal(err)
	}
	herdada, err := q.CriarLista(ctx, db.CriarListaParams{TenantID: c.tenant, EspacoID: c.espaco, PastaID: pasta, Nome: "Herdada", Ordem: "b"})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range []pgtype.UUID{propria, herdada} {
		id := criar(t, q, c.escritorio, db.CriarTarefaParams{}).ID
		if _, err := pool.Exec(ctx, `UPDATE tarefas SET lista_id = $2 WHERE tenant_id = $1 AND id = $3`, c.tenant, l, id); err != nil {
			t.Fatal(err)
		}
	}
	err = ApagarNo(ctx, pool, c.quem(), noPasta, pasta, false)
	e, ok := errors.AsType[*ErrNoComConteudo](err)
	if !ok || e.Listas != 2 || e.Tarefas != 2 {
		t.Fatalf("conta a lista com status próprios e a herdada, com as duas tarefas: %+v %v", e, err)
	}
}

func TestArquivarApagarRestaurarNoPrivadoSao404ParaNaoMembro(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	esp, err := CriarEspaco(ctx, pool, gestorDe(c.escritorio), corpoEspaco{Nome: ptr("Sócios"), Cor: ptr("#112233"), Privado: ptr(true)})
	if err != nil {
		t.Fatal(err)
	}
	id, fora := uuidDe(t, esp.ID), atendenteNovo(t, pool, c.escritorio)
	if _, err := ArquivarNo(ctx, pool, fora, noEspaco, id, true); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("arquivar: não membro = 404: %v", err)
	}
	if err := ApagarNo(ctx, pool, fora, noEspaco, id, true); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("apagar: não membro = 404: %v", err)
	}
	if _, err := RestaurarNo(ctx, pool, fora, noEspaco, id); !errors.Is(err, ErrNoNaoEncontrado) {
		t.Fatalf("restaurar: não membro = 404: %v", err)
	}
}
