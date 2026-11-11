package tarefa

import (
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-D contra o Postgres: tenant e espaço privado (404 em tudo) e o limite de andamento no PUT .../status.

func valores(brutos ...string) []json.RawMessage {
	vs := make([]json.RawMessage, len(brutos))
	for i, b := range brutos {
		vs[i] = json.RawMessage(b)
	}
	return vs
}

func dbDe(pool *pgxpool.Pool) *db.Queries { return db.New(pool) }

func TestVisualizacaoIsolamentoDeTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoClickNM(t, pool), novoClickNM(t, pool)
	ctx := t.Context()
	vs := listar(t, pool, a.quem(), donoLista(a.lista))
	_, err := ListarVisualizacoes(ctx, pool, equipeDoPool(pool), b.quem(), donoLista(a.lista))
	naoEncontrado(t, err)
	id := uuidDe(t, vs[1].ID)
	_, err = VerVisualizacao(ctx, pool, equipeDoPool(pool), b.quem(), id)
	naoEncontrado(t, err)
	if v, err := VerVisualizacao(ctx, pool, equipeDoPool(pool), a.quem(), id); err != nil || v.Dono.Tipo != "lista" {
		t.Fatalf("o A vê a própria visualização com o dono: %+v %v", v, err)
	}
	_, err = EditarVisualizacao(ctx, pool, equipeDoPool(pool), b.quem(), id, EdicaoVisualizacao{Nome: ptr("do B")})
	naoEncontrado(t, err)
	naoEncontrado(t, ApagarVisualizacao(ctx, pool, b.quem(), id))
	dono := donoLista(a.lista)
	_, err = CriarVisualizacao(ctx, pool, equipeDoPool(pool), b.quem(), NovaVisualizacao{Tipo: "lista", Nome: "X", Dono: &dono}, pgtype.UUID{})
	naoEncontrado(t, err)
	for _, v := range listar(t, pool, b.quem(), DonoVisualizacao{Tipo: donoEscritorio}) {
		if v.ID == vs[0].ID || v.ID == vs[1].ID {
			t.Fatal("o escritório do B não pode ver a visualização do A")
		}
	}
}

func TestVisualizacaoDoEspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	ctx := t.Context()
	_, lista, _ := privado(t, pool, c)
	vs := listar(t, pool, c.quem(), donoLista(lista))
	fora := pessoa(t, pool, c.tenant, sessao.Atendente)
	_, err := ListarVisualizacoes(ctx, pool, equipeDoPool(pool), fora, donoLista(lista))
	naoEncontrado(t, err)
	id := uuidDe(t, vs[1].ID)
	_, err = VerVisualizacao(ctx, pool, equipeDoPool(pool), fora, id)
	naoEncontrado(t, err)
	_, err = EditarVisualizacao(ctx, pool, equipeDoPool(pool), fora, id, EdicaoVisualizacao{Nome: ptr("Vi")})
	naoEncontrado(t, err)
	naoEncontrado(t, ApagarVisualizacao(ctx, pool, fora, id))
	dono := donoLista(lista)
	_, err = CriarVisualizacao(ctx, pool, equipeDoPool(pool), fora, NovaVisualizacao{Tipo: "lista", Nome: "X", Dono: &dono}, pgtype.UUID{})
	naoEncontrado(t, err)
}

func TestLimiteDeAndamento(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	ctx := t.Context()
	cinco, zero := int32(5), int32(0)
	novos := []EntradaStatus{{Nome: "A fazer", Cor: "#aabbcc", Grupo: GrupoNaoIniciado},
		{Nome: "Fazendo", Cor: "#aabbcc", Grupo: GrupoAtivo, LimiteAndamento: &cinco},
		{Nome: "Feito", Cor: "#112233", Grupo: GrupoFechado}}
	if _, err := AjustarStatus(ctx, pool, c.quem(), noLista, c.lista, proprios(novos)); err != nil {
		t.Fatal(err)
	}
	cs, err := VerStatus(ctx, pool, c.quem(), noLista, c.lista)
	if err != nil || cs.Itens[0].LimiteAndamento != nil || cs.Itens[1].LimiteAndamento == nil || *cs.Itens[1].LimiteAndamento != 5 {
		t.Fatalf("o limite vai e volta no status, nulo = sem limite: %+v %v", cs, err)
	}
	novos[1].LimiteAndamento = &zero
	_, err = AjustarStatus(ctx, pool, c.quem(), noLista, c.lista, proprios(novos))
	regra(t, err, tituloLimiteAndamento)
}
