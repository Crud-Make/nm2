package tarefa

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-A2 contra o Postgres: funções ligadas, templates de estrutura, arquivar, lixeira e o purgar do job, com
// o tenant A nunca lendo, contando, apagando ou restaurando o do B.

// arvoreCheia cria um espaço (não padrão) com os status do Simples, uma pasta, uma lista na pasta e uma tarefa nela
// com status do espaço (o que obriga o purgar a tirar a tarefa antes do cascade dos status).
type arvoreCheia struct{ espaco, pasta, lista, tarefa pgtype.UUID }

func novaArvoreCheia(t *testing.T, pool *pgxpool.Pool, c clicknm) arvoreCheia {
	t.Helper()
	ctx, q := t.Context(), db.New(pool)
	var a arvoreCheia
	var err error
	if a.espaco, err = q.CriarEspaco(ctx, db.CriarEspacoParams{TenantID: c.tenant, Nome: "Jurídico", Ordem: "b"}); err != nil {
		t.Fatal(err)
	}
	var ids []pgtype.UUID
	var nomes, cores, grupos []string
	var ordens []int32
	for _, s := range modelo(t, q, c.tenant, "Simples") {
		ids, nomes, cores = append(ids, pgtype.UUID{}), append(nomes, s.Nome), append(cores, s.Cor)
		grupos, ordens = append(grupos, s.Grupo), append(ordens, s.Ordem)
	}
	if _, err = q.GravarStatusDoDono(ctx, db.GravarStatusDoDonoParams{TenantID: c.tenant, EspacoID: a.espaco,
		Ids: ids, Nomes: nomes, Cores: cores, Grupos: grupos, Ordens: ordens}); err != nil {
		t.Fatal(err)
	}
	if a.pasta, err = q.CriarPasta(ctx, db.CriarPastaParams{TenantID: c.tenant, EspacoID: a.espaco, Nome: "Casos", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	if a.lista, err = q.CriarLista(ctx, db.CriarListaParams{TenantID: c.tenant, EspacoID: a.espaco, PastaID: a.pasta, Nome: "Abertos", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	a.tarefa = criar(t, q, c.escritorio, db.CriarTarefaParams{}).ID
	if _, err = pool.Exec(ctx, `UPDATE tarefas SET lista_id = $3,
		status_id = (SELECT id FROM status_tarefa WHERE tenant_id = $1 AND espaco_id = $4 ORDER BY ordem LIMIT 1)
		WHERE tenant_id = $1 AND id = $2`, c.tenant, a.tarefa, a.lista, a.espaco); err != nil {
		t.Fatal(err)
	}
	return a
}

func esperaSemLinha(t *testing.T, err error, oque string) {
	t.Helper()
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("%s: queria sem linha, veio %v", oque, err)
	}
}

func TestFuncoesLigadasPorDonoEIsolamento(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoClickNM(t, pool), novoClickNM(t, pool)
	ctx, q := t.Context(), db.New(pool)
	gravar := func(tenant, espaco, lista pgtype.UUID, chaves []string, ligadas []bool) error {
		return q.GravarFuncoesDoDono(ctx, db.GravarFuncoesDoDonoParams{TenantID: tenant, EspacoID: espaco, ListaID: lista,
			Chaves: chaves, Ligadas: ligadas})
	}
	if err := gravar(a.tenant, a.espaco, pgtype.UUID{}, []string{"tempo", "prioridade"}, []bool{false, true}); err != nil {
		t.Fatal(err)
	}
	if err := gravar(a.tenant, a.espaco, pgtype.UUID{}, []string{"tempo"}, []bool{true}); err != nil {
		t.Fatal(err)
	}
	if err := gravar(a.tenant, pgtype.UUID{}, a.lista, []string{"aviso_incompleta"}, []bool{false}); err != nil {
		t.Fatal(err)
	}
	linhagem, err := q.FuncoesLigadasDosDonos(ctx, db.FuncoesLigadasDosDonosParams{TenantID: a.tenant, EspacoID: a.espaco, ListaID: a.lista})
	if err != nil || len(linhagem) != 3 {
		t.Fatalf("o PUT repetido troca a linha do dono, sem duplicar a chave: %+v %v", linhagem, err)
	}
	for _, f := range linhagem {
		if f.Chave == "tempo" && !f.Ligada {
			t.Fatal("o valor regravado vale")
		}
	}
	doB, err := q.FuncoesLigadasDosDonos(ctx, db.FuncoesLigadasDosDonosParams{TenantID: b.tenant, EspacoID: a.espaco, ListaID: a.lista})
	if err != nil || len(doB) != 0 {
		t.Fatalf("o B não lê as funções do A: %+v %v", doB, err)
	}
	if c := codigoPg(gravar(b.tenant, a.espaco, pgtype.UUID{}, []string{"tags"}, []bool{false})); c != "23503" {
		t.Fatalf("o B não grava no espaço do A (FK composta): %s", c)
	}
	if c := codigoPg(gravar(a.tenant, a.espaco, pgtype.UUID{}, []string{"inventada"}, []bool{true})); c != "23514" {
		t.Fatalf("chave fora do catálogo: %s", c)
	}
	if c := codigoPg(gravar(a.tenant, a.espaco, a.lista, []string{"tags"}, []bool{true})); c != "23514" {
		t.Fatalf("dois donos na mesma linha: %s", c)
	}
}

func TestModelosEstruturaIsolamento(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	ctx, q := t.Context(), db.New(pool)
	chave := pgtype.UUID{Bytes: [16]byte{1, 2, 3}, Valid: true}
	novo := db.CriarModeloEstruturaParams{TenantID: a.tenant, Nome: "Contencioso", Tipo: "espaco",
		Estrutura: []byte(`{"pastas":[]}`), CriadoPor: a.usuario, Chave: chave}
	m, err := q.CriarModeloEstrutura(ctx, novo)
	if err != nil {
		t.Fatal(err)
	}
	_, err = q.CriarModeloEstrutura(ctx, novo)
	esperaSemLinha(t, err, "a mesma Idempotency-Key")
	if r, err := q.ModeloEstruturaPorChave(ctx, db.ModeloEstruturaPorChaveParams{TenantID: a.tenant, Chave: chave}); err != nil || r.ID != m.ID {
		t.Fatalf("a chave devolve o já salvo: %+v %v", r, err)
	}
	novo.Nome, novo.Chave = "CONTENCIOSO", pgtype.UUID{}
	if _, err = q.CriarModeloEstrutura(ctx, novo); codigoPg(err) != "23505" {
		t.Fatalf("nome repetido sem diferenciar maiúscula: %v", err)
	}
	novo.TenantID, novo.CriadoPor = b.tenant, b.usuario
	if _, err = q.CriarModeloEstrutura(ctx, novo); err != nil {
		t.Fatalf("o mesmo nome em outro escritório pode: %v", err)
	}
	doA, err := q.ListarModelosEstrutura(ctx, db.ListarModelosEstruturaParams{TenantID: a.tenant, Tipo: pgtype.Text{String: "espaco", Valid: true}})
	if err != nil || len(doA) != 1 || doA[0].ID != m.ID {
		t.Fatalf("o A lista só o dele: %+v %v", doA, err)
	}
	if l, _ := q.ListarModelosEstrutura(ctx, db.ListarModelosEstruturaParams{TenantID: a.tenant, Tipo: pgtype.Text{String: "lista", Valid: true}}); len(l) != 0 {
		t.Fatalf("filtro por tipo: %+v", l)
	}
	_, err = q.BuscarModeloEstrutura(ctx, db.BuscarModeloEstruturaParams{TenantID: b.tenant, ID: m.ID})
	esperaSemLinha(t, err, "o B lendo o template do A")
}

func contarEspaco(t *testing.T, q *db.Queries, tenant, espaco pgtype.UUID) db.ContarConteudoDoNoRow {
	t.Helper()
	r, err := q.ContarConteudoDoNo(t.Context(), db.ContarConteudoDoNoParams{TenantID: tenant, EspacoID: espaco})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestContarEArquivarIsolamento(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoClickNM(t, pool), novoClickNM(t, pool)
	ctx, q := t.Context(), db.New(pool)
	ar := novaArvoreCheia(t, pool, a)
	if r := contarEspaco(t, q, a.tenant, ar.espaco); r.Pastas != 1 || r.Listas != 1 || r.Tarefas != 1 {
		t.Fatalf("o A conta o que está dentro do espaço: %+v", r)
	}
	if r := contarEspaco(t, q, b.tenant, ar.espaco); r.Pastas != 0 || r.Listas != 0 || r.Tarefas != 0 {
		t.Fatalf("o B não conta o do A: %+v", r)
	}
	if r, _ := q.ContarConteudoDoNo(ctx, db.ContarConteudoDoNoParams{TenantID: a.tenant, ListaID: ar.lista}); r.Listas != 0 || r.Tarefas != 1 {
		t.Fatalf("a lista conta as tarefas dela: %+v", r)
	}
	if n, err := q.ArquivarEspaco(ctx, db.ArquivarEspacoParams{TenantID: b.tenant, ID: ar.espaco, Arquivar: true}); err != nil || n != 0 {
		t.Fatalf("o B não arquiva o espaço do A: %d %v", n, err)
	}
	if n, _ := q.ArquivarPasta(ctx, db.ArquivarPastaParams{TenantID: a.tenant, ID: ar.pasta, Arquivar: true}); n != 1 {
		t.Fatal("o A arquiva a pasta")
	}
	if n, _ := q.ArquivarPasta(ctx, db.ArquivarPastaParams{TenantID: a.tenant, ID: ar.pasta, Arquivar: true}); n != 0 {
		t.Fatal("arquivar de novo não muda nada")
	}
	if n, _ := q.ArquivarPasta(ctx, db.ArquivarPastaParams{TenantID: a.tenant, ID: ar.pasta}); n != 1 {
		t.Fatal("o A desarquiva a pasta")
	}
}

func TestApagarERestaurarIsolamento(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoClickNM(t, pool), novoClickNM(t, pool)
	ctx, q := t.Context(), db.New(pool)
	ar := novaArvoreCheia(t, pool, a)
	_, err := q.ApagarEspaco(ctx, db.ApagarEspacoParams{TenantID: b.tenant, ID: ar.espaco, Confirmar: true})
	esperaSemLinha(t, err, "o B apagando o espaço do A")
	_, err = q.ApagarEspaco(ctx, db.ApagarEspacoParams{TenantID: a.tenant, ID: ar.espaco})
	esperaSemLinha(t, err, "espaço com conteúdo sem confirmar")
	_, err = q.ApagarEspaco(ctx, db.ApagarEspacoParams{TenantID: a.tenant, ID: a.espaco, Confirmar: true})
	esperaSemLinha(t, err, "o espaço padrão")
	quando, err := q.ApagarEspaco(ctx, db.ApagarEspacoParams{TenantID: a.tenant, ID: ar.espaco, Confirmar: true})
	if err != nil {
		t.Fatal(err)
	}
	lista, err := q.BuscarLista(ctx, db.BuscarListaParams{TenantID: a.tenant, ID: ar.lista})
	if err != nil || lista.ApagadoEm != quando {
		t.Fatalf("a cascata grava o mesmo apagado_em: %v %v %v", lista.ApagadoEm, quando, err)
	}
	desde := pgtype.Timestamptz{Time: time.Now().Add(-30 * 24 * time.Hour), Valid: true}
	itens, err := q.ListarLixeira(ctx, db.ListarLixeiraParams{TenantID: a.tenant, Desde: desde})
	if err != nil || len(itens) != 1 || itens[0].Tipo != "espaco" || itens[0].ID != ar.espaco {
		t.Fatalf("a lixeira do A mostra só o espaço (o de dentro volta com ele): %+v %v", itens, err)
	}
	if doB, _ := q.ListarLixeira(ctx, db.ListarLixeiraParams{TenantID: b.tenant, Desde: desde}); len(doB) != 0 {
		t.Fatalf("o B não vê a lixeira do A: %+v", doB)
	}
	_, err = q.RestaurarEspaco(ctx, db.RestaurarEspacoParams{TenantID: b.tenant, ID: ar.espaco})
	esperaSemLinha(t, err, "o B restaurando o espaço do A")
	if _, err = q.RestaurarEspaco(ctx, db.RestaurarEspacoParams{TenantID: a.tenant, ID: ar.espaco}); err != nil {
		t.Fatal(err)
	}
	if r := contarEspaco(t, q, a.tenant, ar.espaco); r.Pastas != 1 || r.Listas != 1 || r.Tarefas != 1 {
		t.Fatalf("o restaurar devolve o que apagou junto: %+v", r)
	}
	_, err = q.RestaurarEspaco(ctx, db.RestaurarEspacoParams{TenantID: a.tenant, ID: ar.espaco})
	esperaSemLinha(t, err, "restaurar o que não está na lixeira")
}

func TestPurgarLixeira(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoClickNM(t, pool), novoClickNM(t, pool)
	ctx, q := t.Context(), db.New(pool)
	velha, nova := novaArvoreCheia(t, pool, a), novaArvoreCheia(t, pool, b)
	for _, x := range []struct {
		tenant pgtype.UUID
		espaco pgtype.UUID
	}{{a.tenant, velha.espaco}, {b.tenant, nova.espaco}} {
		if _, err := q.ApagarEspaco(ctx, db.ApagarEspacoParams{TenantID: x.tenant, ID: x.espaco, Confirmar: true}); err != nil {
			t.Fatal(err)
		}
	}
	for _, tabela := range []string{"espacos", "pastas", "listas"} {
		if _, err := pool.Exec(ctx, `UPDATE `+tabela+` SET apagado_em = now() - interval '31 days'
			WHERE tenant_id = $1 AND apagado_em IS NOT NULL`, a.tenant); err != nil {
			t.Fatal(err)
		}
	}
	purgar := func() int64 {
		antes := pgtype.Timestamptz{Time: time.Now().Add(-30 * 24 * time.Hour), Valid: true}
		itens, err := q.ItensParaPurgar(ctx, db.ItensParaPurgarParams{AntesDe: antes, Limite: 1000})
		if err != nil {
			t.Fatal(err)
		}
		var p db.PurgarLixeiraParams
		for _, i := range itens {
			if i.TenantID == b.tenant {
				t.Fatalf("o apagado há menos de 30 dias não purga: %+v", i)
			}
			p.TenantIds, p.Tipos, p.Ids = append(p.TenantIds, i.TenantID), append(p.Tipos, i.Tipo), append(p.Ids, i.ID)
		}
		p.AntesDe = antes
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx) //nolint:errcheck // depois do commit o rollback não faz nada
		qt := q.WithTx(tx)
		n, err := qt.PurgarTarefasDaLixeira(ctx, db.PurgarTarefasDaLixeiraParams(p))
		if err != nil {
			t.Fatal(err)
		}
		if err := qt.PurgarLixeira(ctx, p); err != nil {
			t.Fatalf("o cascade dos status não esbarra nas tarefas: %v", err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := purgar(); n != 1 {
		t.Fatalf("a tarefa da lista purgada sai: %d", n)
	}
	_, err := q.BuscarLista(ctx, db.BuscarListaParams{TenantID: a.tenant, ID: velha.lista})
	esperaSemLinha(t, err, "a lista do espaço purgado")
	if n := purgar(); n != 0 {
		t.Fatalf("rodar de novo não acha nada: %d", n)
	}
	if _, err := q.BuscarLista(ctx, db.BuscarListaParams{TenantID: b.tenant, ID: nova.lista}); err != nil {
		t.Fatalf("o do B, dentro dos 30 dias, fica: %v", err)
	}
}
