package tarefa

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-B, item 15, contra o Postgres: resposta de um nível, menção e atribuição na Central, só o autor edita o
// texto, idempotência, reações, tenant e espaço privado.

// equipeDoPool é o Donos dos testes: o nome de cada usuário do tenant, como o usuario.Modulo.
func equipeDoPool(pool *pgxpool.Pool) Donos {
	return Donos{Nomes: func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		out := map[pgtype.UUID]string{}
		for _, id := range ids {
			var nome string
			if pool.QueryRow(ctx, `SELECT nome FROM usuarios WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&nome) == nil {
				out[id] = nome
			}
		}
		return out, nil
	}}
}

// paraLista põe a tarefa na lista e no status direto no banco (o lugar não é o assunto destes testes).
func paraLista(t *testing.T, pool *pgxpool.Pool, c clicknm, tarefa, lista, status pgtype.UUID) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `UPDATE tarefas SET lista_id = $3, status_id = $4 WHERE tenant_id = $1 AND id = $2`,
		c.tenant, tarefa, lista, status); err != nil {
		t.Fatal(err)
	}
}

// avisosAbertos lista os títulos dos avisos abertos do tipo para a tarefa (a referência dos avisos de comentário).
func avisosAbertos(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, tipo string, tarefa pgtype.UUID) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT titulo FROM avisos WHERE tenant_id = $1 AND tipo = $2 AND ref_id = $3::uuid AND status = 'aberto'`,
		tenant, tipo, tarefa)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var titulos []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		titulos = append(titulos, s)
	}
	return titulos
}

func TestComentarioRespostaMencaoEAviso(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	bia := atendenteNovo(t, pool, c.escritorio)
	pai, err := CriarComentario(ctx, pool, d, c.quem(), tarefa, NovoComentario{Texto: "Começo", Mencionados: []pgtype.UUID{bia.UsuarioID}})
	if err != nil {
		t.Fatal(err)
	}
	if n := testebanco.Eventos(t, pool, c.tenant, "tarefa.comentada.v1"); n != 1 {
		t.Fatalf("tarefa.comentada.v1 = %d, quer 1", n)
	}
	if av := avisosAbertos(t, pool, c.tenant, "tarefa_mencao", tarefa); len(av) != 1 || av[0] != "Menção num comentário: Bia" {
		t.Fatalf("aviso de menção = %v", av)
	}
	r1, err := CriarComentario(ctx, pool, d, bia, tarefa, NovoComentario{Texto: "Resposta", PaiID: uuidDe(t, pai.ID)})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := CriarComentario(ctx, pool, d, c.quem(), tarefa, NovoComentario{Texto: "Resposta à resposta", PaiID: uuidDe(t, r1.ID)})
	if err != nil || r2.PaiID != pai.ID {
		t.Fatalf("a resposta à resposta devia ir para o pai: %+v %v", r2, err)
	}
	topo, err := ListarComentarios(ctx, pool, d, c.quem(), tarefa, pgtype.UUID{})
	if err != nil || len(topo) != 1 || topo[0].Respostas == nil || *topo[0].Respostas != 2 {
		t.Fatalf("lista de cima = %+v %v, quer o pai com 2 respostas", topo, err)
	}
	respostas, err := ListarComentarios(ctx, pool, d, c.quem(), tarefa, uuidDe(t, pai.ID))
	if err != nil || len(respostas) != 2 {
		t.Fatalf("respostas = %d %v", len(respostas), err)
	}
	fora := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	_, err = CriarComentario(ctx, pool, d, c.quem(), tarefa, NovoComentario{Texto: "x", Mencionados: []pgtype.UUID{fora}})
	if !ehRegra(err, 422) {
		t.Fatalf("mencionado fora da equipe devia dar 422: %v", err)
	}
}

func TestEditarMencaoTrocaOAvisoSemDuplicar(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	bia := atendenteNovo(t, pool, c.escritorio)
	pai, err := CriarComentario(ctx, pool, d, c.quem(), tarefa, NovoComentario{Texto: "Começo", Mencionados: []pgtype.UUID{bia.UsuarioID}})
	if err != nil {
		t.Fatal(err)
	}
	// editar (duas vezes) acrescentando um mencionado troca o aviso aberto, sem duplicar
	nova := atendenteNovo(t, pool, c.escritorio)
	e := EdicaoComentario{Mencionados: []pgtype.UUID{bia.UsuarioID, nova.UsuarioID}}
	if _, err := EditarComentario(ctx, pool, d, c.quem(), uuidDe(t, pai.ID), e); err != nil {
		t.Fatal(err)
	}
	if _, err := EditarComentario(ctx, pool, d, c.quem(), uuidDe(t, pai.ID), e); err != nil {
		t.Fatal(err)
	}
	if av := avisosAbertos(t, pool, c.tenant, "tarefa_mencao", tarefa); len(av) != 1 || av[0] != "Menção num comentário: Bia, Bia" {
		t.Fatalf("aviso depois de editar = %v, quer um só com os dois nomes", av)
	}
}

// atendenteChamado é o atendenteNovo com outro nome, para o título do aviso distinguir as pessoas.
func atendenteChamado(t *testing.T, pool *pgxpool.Pool, e escritorio, nome string) sessao.Identidade {
	t.Helper()
	q := atendenteNovo(t, pool, e)
	if _, err := pool.Exec(t.Context(), `UPDATE usuarios SET nome = $3 WHERE tenant_id = $1 AND id = $2`, e.tenant, q.UsuarioID, nome); err != nil {
		t.Fatal(err)
	}
	return q
}

func TestMencaoNovaNaoApagaAAnterior(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	bia, ana := atendenteChamado(t, pool, c.escritorio, "Bia"), atendenteChamado(t, pool, c.escritorio, "Ana")
	for _, quem := range []sessao.Identidade{bia, ana} {
		n := NovoComentario{Texto: "Veja", Mencionados: []pgtype.UUID{quem.UsuarioID}, AtribuidoA: quem.UsuarioID}
		if _, err := CriarComentario(ctx, pool, d, c.quem(), tarefa, n); err != nil {
			t.Fatal(err)
		}
	}
	if av := avisosAbertos(t, pool, c.tenant, "tarefa_mencao", tarefa); len(av) != 1 || av[0] != "Menção num comentário: Ana, Bia" {
		t.Fatalf("a menção da Ana apagou a da Bia: %v, quer um aviso aberto com os dois", av)
	}
	if av := avisosAbertos(t, pool, c.tenant, "tarefa_comentario_atribuido", tarefa); len(av) != 1 || av[0] != "Comentário atribuído a Ana, Bia" {
		t.Fatalf("a atribuição da Ana apagou a da Bia: %v", av)
	}
}

func TestResolverOAtribuidoResolveOAviso(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	bia := atendenteChamado(t, pool, c.escritorio, "Bia")
	com, err := CriarComentario(ctx, pool, d, c.quem(), tarefa, NovoComentario{Texto: "Faça", AtribuidoA: bia.UsuarioID})
	if err != nil {
		t.Fatal(err)
	}
	if av := avisosAbertos(t, pool, c.tenant, "tarefa_comentario_atribuido", tarefa); len(av) != 1 || av[0] != "Comentário atribuído a Bia" {
		t.Fatalf("atribuir devia avisar: %v", av)
	}
	sim := true
	if _, err := EditarComentario(ctx, pool, d, bia, uuidDe(t, com.ID), EdicaoComentario{Resolvido: &sim}); err != nil {
		t.Fatal(err)
	}
	if av := avisosAbertos(t, pool, c.tenant, "tarefa_comentario_atribuido", tarefa); len(av) != 0 {
		t.Fatalf("sem atribuído aberto o aviso de atribuição devia ser resolvido: %v", av)
	}
}

func TestComentarioSoOAutorMudaOTexto(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	bia := atendenteNovo(t, pool, c.escritorio)
	com, err := CriarComentario(ctx, pool, d, c.quem(), tarefa, NovoComentario{Texto: "Original"})
	if err != nil {
		t.Fatal(err)
	}
	id := uuidDe(t, com.ID)
	if _, err := EditarComentario(ctx, pool, d, bia, id, EdicaoComentario{Texto: pgtype.Text{String: "Mudei", Valid: true}}); !errors.Is(err, ErrSoAutor) {
		t.Fatalf("outra pessoa mudou o texto: %v", err)
	}
	if _, err := EditarComentario(ctx, pool, d, bia, id, EdicaoComentario{Mencionados: []pgtype.UUID{}}); !errors.Is(err, ErrSoAutor) {
		t.Fatalf("outra pessoa mudou as menções: %v", err)
	}
	sim := true
	got, err := EditarComentario(ctx, pool, d, bia, id, EdicaoComentario{MudarAtribuido: true, AtribuidoA: bia.UsuarioID, Resolvido: &sim})
	if err != nil || got.AtribuidoA == nil || got.ResolvidoPor == nil || got.ResolvidoPor.ID != bia.UsuarioID.String() {
		t.Fatalf("atribuir e resolver são livres: %+v %v", got, err)
	}
	got, err = EditarComentario(ctx, pool, d, c.quem(), id, EdicaoComentario{Texto: pgtype.Text{String: "Corrigido", Valid: true}})
	if err != nil || got.Texto != "Corrigido" || got.EditadoEm == nil {
		t.Fatalf("o autor edita e grava editadoEm: %+v %v", got, err)
	}
	if err := ApagarComentario(ctx, pool, nil, bia, id); !errors.Is(err, ErrSoAutor) {
		t.Fatalf("outra pessoa apagou: %v", err)
	}
	if err := ApagarComentario(ctx, pool, nil, c.quem(), id); err != nil {
		t.Fatal(err)
	}
}

func TestComentarioChaveReacaoTenantEPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c, b := novoClickNM(t, pool), novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	chave := pgtype.UUID{Bytes: [16]byte{9, 9}, Valid: true}
	um, err := CriarComentario(ctx, pool, d, c.quem(), tarefa, NovoComentario{Texto: "Uma vez", Chave: chave})
	if err != nil {
		t.Fatal(err)
	}
	dois, err := CriarComentario(ctx, pool, d, c.quem(), tarefa, NovoComentario{Texto: "Uma vez", Chave: chave})
	if err != nil || dois.ID != um.ID {
		t.Fatalf("a mesma chave devia devolver o mesmo: %s %s %v", um.ID, dois.ID, err)
	}
	id := uuidDe(t, um.ID)
	for range 2 {
		if _, err := ReagirComentario(ctx, pool, d, c.quem(), id, "👍", false); err != nil {
			t.Fatal(err)
		}
	}
	got, err := ReagirComentario(ctx, pool, d, c.quem(), id, "✅", false)
	if err != nil || len(got.Reacoes) != 2 || len(got.Reacoes[0].UsuarioIDs) != 1 {
		t.Fatalf("reações = %+v %v", got.Reacoes, err)
	}
	if _, err := ReagirComentario(ctx, pool, d, c.quem(), id, "🙃", false); !ehRegra(err, 422) {
		t.Fatalf("emoji fora do chat devia dar 422: %v", err)
	}
	if _, err := ReagirComentario(ctx, pool, d, b.quem(), id, "👍", false); !errors.Is(err, ErrComentarioNaoEncontrado) {
		t.Fatalf("o tenant B reagiu ao comentário de A: %v", err)
	}
	if _, err := ListarComentarios(ctx, pool, d, b.quem(), tarefa, pgtype.UUID{}); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("o tenant B leu os comentários de A: %v", err)
	}
	_, lista, st := privado(t, pool, c)
	paraLista(t, pool, c, tarefa, lista, uuidDe(t, st["A fazer"]))
	fora := atendenteNovo(t, pool, c.escritorio)
	if _, err := ListarComentarios(ctx, pool, d, fora, tarefa, pgtype.UUID{}); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("não membro leu comentário do espaço privado: %v", err)
	}
	if _, err := EditarComentario(ctx, pool, d, fora, id, EdicaoComentario{Resolvido: new(bool)}); !errors.Is(err, ErrComentarioNaoEncontrado) {
		t.Fatalf("não membro resolveu comentário do espaço privado: %v", err)
	}
	if _, err := ListarObservacoes(ctx, pool, fora, tarefa); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("as observações da 045 deviam seguir o privado: %v", err)
	}
}
