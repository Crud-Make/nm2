package tarefa

import (
	"errors"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-E1 contra o Postgres: os dados dos eventos de tarefa, a leitura sem sessão e o nó do escopo.

func criarNaTx(t *testing.T, pool *pgxpool.Pool, c clicknm, criadaPor pgtype.UUID, n Nova) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		var err error
		id, err = CriarNaTransacao(t.Context(), tx, c.tenant, criadaPor, n)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// dadosDe devolve os dados dos eventos do nome publicados para a tarefa.
func dadosDe(t *testing.T, pool *pgxpool.Pool, tenant, tarefa pgtype.UUID, nome eventos.Nome) []map[string]string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT dados FROM eventos WHERE tenant_id = $1 AND nome = $2 AND dados->>'tarefaId' = $3
		ORDER BY criado_em`, tenant, string(nome), tarefa.String())
	if err != nil {
		t.Fatal(err)
	}
	ds, err := pgx.CollectRows(rows, pgx.RowTo[map[string]string])
	if err != nil {
		t.Fatal(err)
	}
	return ds
}

func esperarFonte(t *testing.T, pool *pgxpool.Pool, c clicknm, tarefa pgtype.UUID, nome eventos.Nome, fonte Fonte) map[string]string {
	t.Helper()
	ds := dadosDe(t, pool, c.tenant, tarefa, nome)
	if len(ds) != 1 || ds[0]["fonte"] != string(fonte) {
		t.Fatalf("%s da tarefa devia sair uma vez com fonte %s: %v", nome, fonte, ds)
	}
	return ds[0]
}

func TestEventosDeTarefaLevamIDEFonte(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	st := statusPorNome(t, pool, c, NoEspaco, c.espaco)
	tarefa := criarNaTx(t, pool, c, c.usuario, Nova{Descricao: "Peticionar", ResponsavelID: c.usuario})
	esperarFonte(t, pool, c, tarefa, EventoCriada, FontePessoa)
	doAgente := criarNaTx(t, pool, c, pgtype.UUID{}, Nova{Descricao: "Ligar"})
	esperarFonte(t, pool, c, doAgente, EventoCriada, FonteAgente)

	antes := lugarDe(t, pool, c, tarefa).StatusID
	if _, err := MudarLugar(ctx, pool, c.quem(), tarefa, uuidDe(t, st["Em andamento"]), pgtype.UUID{}); err != nil {
		t.Fatal(err)
	}
	d := esperarFonte(t, pool, c, tarefa, EventoStatusMudou, FontePessoa)
	if d["deStatusId"] != antes.String() || d["paraStatusId"] != st["Em andamento"] {
		t.Fatalf("status_mudou devia levar de e para: %v", d)
	}
	if _, err := CriarObservacao(ctx, pool, c.quem(), tarefa, "Falei com o cliente"); err != nil {
		t.Fatal(err)
	}
	esperarFonte(t, pool, c, tarefa, EventoComentada, FontePessoa)
	if _, err := MudarStatus(ctx, pool, c.quem(), tarefa, "concluida"); err != nil {
		t.Fatal(err)
	}
	esperarFonte(t, pool, c, tarefa, EventoConcluida, FontePessoa)
	// o lugar e a conclusão são duas escritas: duas atualizações, as duas da pessoa
	for _, d := range dadosDe(t, pool, c.tenant, tarefa, EventoAtualizada) {
		if d["fonte"] != string(FontePessoa) {
			t.Fatalf("atualizada sem a fonte da pessoa: %v", d)
		}
	}
}

func TestFonteDaCriacaoPelaOrigem(t *testing.T) {
	gente := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	casos := []struct {
		origem string
		por    pgtype.UUID
		quero  Fonte
	}{
		{OrigemPessoa, gente, FontePessoa}, {OrigemPessoa, pgtype.UUID{}, FonteAgente}, {OrigemAgenteTarefas, pgtype.UUID{}, FonteAgente},
		{OrigemOrquestrador, gente, FonteAgente}, {"importacao", gente, FonteImportacao}, {"recorrencia", gente, FonteRecorrencia},
		{OrigemFormulario, pgtype.UUID{}, FonteFormulario},
	}
	for _, k := range casos {
		if got := fonteDaCriacao(k.origem, k.por); got != k.quero {
			t.Errorf("origem %s: fonte %s, quero %s", k.origem, got, k.quero)
		}
	}
}

func TestAlvoDaTarefaLeSemSessao(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	tarefa := criarNaTx(t, pool, c, c.usuario, Nova{Descricao: "Peticionar", ResponsavelID: c.usuario, Prioridade: "alta", Prazo: prazoEm(0)})
	var tag pgtype.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO tags_tarefa (tenant_id, espaco_id, nome, cor) VALUES ($1, $2, 'Urgente', '#000000')
		RETURNING id`, c.tenant, c.espaco).Scan(&tag); err != nil {
		t.Fatal(err)
	}
	if err := aplicarListasNaTx(t, pool, c, tarefa, Listas{TagIDs: []pgtype.UUID{tag}}); err != nil {
		t.Fatal(err)
	}
	a, err := AlvoDaTarefa(ctx, pool, c.tenant, tarefa)
	if err != nil {
		t.Fatal(err)
	}
	quero := AlvoTarefa{ID: tarefa, ListaID: c.lista, EspacoID: c.espaco, StatusID: lugarDe(t, pool, c, tarefa).StatusID,
		Grupo: string(GrupoNaoIniciado), Prioridade: "alta", Nome: "Peticionar", Tipo: a.Tipo, Prazo: a.Prazo,
		Responsaveis: []pgtype.UUID{c.usuario}, Tags: []pgtype.UUID{tag}}
	if !reflect.DeepEqual(a, quero) || !a.Prazo.Valid {
		t.Fatalf("alvo errado:\n%+v\nquero\n%+v", a, quero)
	}
	if _, err := pool.Exec(ctx, `UPDATE tarefas SET arquivada_em = now() WHERE tenant_id = $1 AND id = $2`, c.tenant, tarefa); err != nil {
		t.Fatal(err)
	}
	if a, err := AlvoDaTarefa(ctx, pool, c.tenant, tarefa); err != nil || !a.Arquivada {
		t.Fatalf("arquivada devia voltar marcada: %+v %v", a, err)
	}
	b := novoClickNM(t, pool)
	if _, err := AlvoDaTarefa(ctx, pool, b.tenant, tarefa); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("tenant B lendo a tarefa de A: %v", err)
	}
	if err := Apagar(ctx, pool, sessao.Identidade{TenantID: c.tenant, Papel: sessao.Admin}, tarefa); err != nil {
		t.Fatal(err)
	}
	if _, err := AlvoDaTarefa(ctx, pool, c.tenant, tarefa); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("apagada devia dar ErrNaoEncontrada: %v", err)
	}
}

func aplicarListasNaTx(t *testing.T, pool *pgxpool.Pool, c clicknm, tarefa pgtype.UUID, l Listas) error {
	t.Helper()
	return pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error { return aplicarListas(t.Context(), tx, c.tenant, tarefa, l) })
}

func TestNoExisteSoNoTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	a, b := novoClickNM(t, pool), novoClickNM(t, pool)
	pasta, err := db.New(pool).CriarPasta(ctx, db.CriarPastaParams{TenantID: a.tenant, EspacoID: a.espaco, Nome: "Casos", Ordem: "a"})
	if err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		tenant pgtype.UUID
		tipo   string
		no     pgtype.UUID
		quero  bool
	}{
		{a.tenant, "espaco", a.espaco, true}, {a.tenant, "pasta", pasta, true}, {a.tenant, "lista", a.lista, true},
		{a.tenant, "lista", a.espaco, false}, {a.tenant, "galho", a.espaco, false},
		{b.tenant, "espaco", a.espaco, false}, {b.tenant, "pasta", pasta, false}, {b.tenant, "lista", a.lista, false},
	}
	for _, k := range casos {
		if got, err := NoExiste(ctx, pool, k.tenant, k.tipo, k.no); err != nil || got != k.quero {
			t.Errorf("%s %v no tenant %v: %v %v, quero %v", k.tipo, k.no, k.tenant, got, err, k.quero)
		}
	}
}
