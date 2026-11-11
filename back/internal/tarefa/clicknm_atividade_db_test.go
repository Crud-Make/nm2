package tarefa

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-B, item 17, contra o Postgres: comentários e histórico juntos, mais novo primeiro, filtro, e o cursor
// antesDe que não perde nem repete as linhas de uma mesma escrita (mesmo instante) no corte da página.

func TestAtividadePaginaSemCortarOInstante(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	d := equipeDoPool(pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	// 45 mudanças em instantes diferentes, depois 10 de uma escrita só (mesmo instante), as mais novas
	_, err := pool.Exec(ctx, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, fonte, em)
		SELECT $1, $2, 'prazo', 'pessoa', now() - interval '1 hour' - g * interval '1 minute' FROM generate_series(1, 45) g`, c.tenant, tarefa)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, fonte, em)
		SELECT $1, $2, 'campo' || g, 'pessoa', now() - interval '30 minutes' FROM generate_series(1, 10) g`, c.tenant, tarefa)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CriarComentario(ctx, pool, d, c.quem(), tarefa, NovoComentario{Texto: "O mais novo"}); err != nil {
		t.Fatal(err)
	}
	vistos := percorrerAtividade(t, pool, d, c, tarefa)
	if len(vistos) != 56 {
		t.Fatalf("viu %d itens, quer 56 (1 comentário e 55 mudanças)", len(vistos))
	}
	p, err := Atividade(ctx, pool, d, c.quem(), tarefa, "comentarios", pgtype.Timestamptz{})
	if err != nil || len(p.Itens) != 1 || p.TemMais {
		t.Fatalf("filtro comentarios = %d %v", len(p.Itens), err)
	}
}

// percorrerAtividade lê todas as páginas pelo cursor e falha se um item vier repetido.
func percorrerAtividade(t *testing.T, pool *pgxpool.Pool, d Donos, c clicknm, tarefa pgtype.UUID) map[string]bool {
	t.Helper()
	ctx := t.Context()
	vistos := map[string]bool{}
	var antes pgtype.Timestamptz
	for pagina := 1; ; pagina++ {
		p, err := Atividade(ctx, pool, d, c.quem(), tarefa, "tudo", antes)
		if err != nil {
			t.Fatal(err)
		}
		if pagina == 1 && (p.Itens[0].Tipo != "comentario" || p.Itens[0].Comentario == nil || len(p.Itens) > atividadeMax) {
			t.Fatalf("a primeira página começa pelo comentário e tem até 50: %+v", p.Itens[0])
		}
		for _, it := range p.Itens {
			id := it.Tipo
			if it.Historico != nil {
				id = it.Historico.ID
			}
			if vistos[id] {
				t.Fatalf("item repetido entre páginas: %s", id)
			}
			vistos[id] = true
		}
		if !p.TemMais {
			break
		}
		antes = pgtype.Timestamptz{Time: p.Itens[len(p.Itens)-1].Em, Valid: true}
	}
	return vistos
}
