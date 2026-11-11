package tarefa

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Correções do QA da 055-B contra o Postgres: a Atividade e o aviso de comentário não vazam a tarefa de espaço
// privado, desligar a ligação com a invisível é 404, e as menções e atribuições se acumulam no aviso da tarefa.

// tarefaPrivada cria "Sigilo B" na lista do espaço privado (o atendente novo não é membro).
func tarefaPrivada(t *testing.T, pool *pgxpool.Pool, c clicknm) (tarefa, lista pgtype.UUID) {
	t.Helper()
	_, lista, st := privado(t, pool, c)
	tarefa = naEntrada(t, pool, c, db.CriarTarefaParams{Descricao: "Sigilo B"})
	paraLista(t, pool, c, tarefa, lista, uuidDe(t, st["A fazer"]))
	return tarefa, lista
}

// historicoDaAtividade é o JSON das linhas de histórico da primeira página, para procurar o que vazou.
func historicoDaAtividade(t *testing.T, pool *pgxpool.Pool, quem sessao.Identidade, tarefa pgtype.UUID) string {
	t.Helper()
	p, err := Atividade(t.Context(), pool, equipeDoPool(pool), quem, tarefa, "historico", pgtype.Timestamptz{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(p.Itens)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAtividadeMascaraTarefaEListaPrivadas(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a := naEntrada(t, pool, c, db.CriarTarefaParams{Descricao: "Pública A"})
	b, lista := tarefaPrivada(t, pool, c)
	if _, err := LigarDependencia(ctx, pool, c.quem(), a, Dependencia{Espera: a, EsperaPor: b, Campo: "esperaPorId"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Relacionar(ctx, pool, c.quem(), a, b); err != nil {
		t.Fatal(err)
	}
	// a tarefa saiu da lista privada e da tarefa de cima privada
	if _, err := pool.Exec(ctx, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, fonte)
		VALUES ($1, $2, 'listaId', to_jsonb($3::text), to_jsonb($4::text), 'pessoa'),
		       ($1, $2, 'tarefaPaiId', to_jsonb($5::text), NULL, 'pessoa')`,
		c.tenant, a, lista.String(), c.lista.String(), b.String()); err != nil {
		t.Fatal(err)
	}
	fora := atendenteNovo(t, pool, c.escritorio)
	h := historicoDaAtividade(t, pool, fora, a)
	if strings.Contains(h, "Sigilo") || strings.Contains(h, b.String()) || strings.Contains(h, lista.String()) {
		t.Fatalf("a Atividade vazou a tarefa ou a lista privada para quem não é membro: %s", h)
	}
	if n := strings.Count(h, `{"semAcesso":true}`); n != 4 {
		t.Fatalf("esperaPor, relacionadas, listaId e tarefaPaiId deviam vir mascarados (4), vieram %d: %s", n, h)
	}
	if !strings.Contains(h, c.lista.String()) {
		t.Fatalf("a lista pública some da Atividade: %s", h)
	}
	if h := historicoDaAtividade(t, pool, c.quem(), a); !strings.Contains(h, "Sigilo B") || strings.Contains(h, "semAcesso") {
		t.Fatalf("o admin vê o espaço privado e deve ler o nome: %s", h)
	}
}

func TestDesligarComTarefaInvisivelE404(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a := naEntrada(t, pool, c, db.CriarTarefaParams{})
	b, _ := tarefaPrivada(t, pool, c)
	if _, err := LigarDependencia(ctx, pool, c.quem(), a, Dependencia{Espera: a, EsperaPor: b, Campo: "esperaPorId"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Relacionar(ctx, pool, c.quem(), a, b); err != nil {
		t.Fatal(err)
	}
	fora := atendenteNovo(t, pool, c.escritorio)
	if err := DesligarDependencia(ctx, pool, fora, a, b); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("desligar a dependência com a tarefa invisível devia ser 404: %v", err)
	}
	if err := Desrelacionar(ctx, pool, fora, a, b); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("desfazer a relação com a tarefa invisível devia ser 404: %v", err)
	}
	if linhasDeHistorico(t, pool, c.tenant, a, campoEsperaPor) != 1 || linhasDeHistorico(t, pool, c.tenant, a, campoRelacionadas) != 1 {
		t.Fatal("a recusa devia desfazer a transação: a ligação e o histórico ficam como estavam")
	}
	sem := pgtype.UUID{Bytes: [16]byte{7}, Valid: true}
	if err := DesligarDependencia(ctx, pool, fora, a, sem); err != nil {
		t.Fatalf("ligação que não existe segue 204: %v", err)
	}
}

// avisoComCorpo devolve título e corpo dos avisos abertos do tipo para a tarefa.
func avisoComCorpo(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, tipo string, tarefa pgtype.UUID) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT titulo || ' | ' || coalesce(corpo, '') FROM avisos
		WHERE tenant_id = $1 AND tipo = $2 AND ref_id = $3::uuid AND status = 'aberto' ORDER BY titulo`, tenant, tipo, tarefa)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func TestAvisoDeComentarioNaoLevaONomeDaTarefa(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	b, _ := tarefaPrivada(t, pool, c)
	bia := atendenteNovo(t, pool, c.escritorio)
	n := NovoComentario{Texto: "Veja", Mencionados: []pgtype.UUID{bia.UsuarioID}, AtribuidoA: bia.UsuarioID}
	if _, err := CriarComentario(t.Context(), pool, equipeDoPool(pool), c.quem(), b, n); err != nil {
		t.Fatal(err)
	}
	for _, tipo := range []string{"tarefa_mencao", "tarefa_comentario_atribuido"} {
		av := avisoComCorpo(t, pool, c.tenant, tipo, b)
		if len(av) != 1 || strings.Contains(av[0], "Sigilo") || !strings.HasSuffix(av[0], corpoAvisoComentario) {
			t.Fatalf("o aviso %s na Central vazou o nome da tarefa privada: %v", tipo, av)
		}
	}
}

func TestObservacaoPublicaComentada(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoClickNM(t, pool)
	tarefa := naEntrada(t, pool, c, db.CriarTarefaParams{})
	if _, err := CriarObservacao(t.Context(), pool, c.quem(), tarefa, "Liguei"); err != nil {
		t.Fatal(err)
	}
	if n := testebanco.Eventos(t, pool, c.tenant, "tarefa.comentada.v1"); n != 1 {
		t.Fatalf("a observação da 045 devia publicar tarefa.comentada.v1 como o comentário: %d", n)
	}
}
