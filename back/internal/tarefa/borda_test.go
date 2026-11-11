package tarefa

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Revisão da 045-A: NUL na borda, FK que some entre a conferência e a gravação, total além da última página.

func TestTarefas_NULDa422(t *testing.T) {
	m := novaMesa(t)
	if st, e := m.pedir(t, "a", http.MethodPost, "/v1/tarefas", `{"descricao":"a\u0000b"}`); st != http.StatusUnprocessableEntity || e["title"] != tituloDescricao {
		t.Errorf("descrição com NUL = %d %v", st, e)
	}
	id := m.nova(t, "a", `{"descricao":"ok"}`)
	if st, e := m.pedir(t, "a", http.MethodPatch, "/v1/tarefas/"+id, `{"descricao":"a\u0000b"}`); st != http.StatusUnprocessableEntity {
		t.Errorf("editar com NUL = %d %v", st, e)
	}
	if st, e := m.pedir(t, "a", http.MethodPost, "/v1/tarefas/"+id+"/observacoes", `{"texto":"a\u0000b"}`); st != http.StatusUnprocessableEntity || e["title"] != tituloTexto {
		t.Errorf("observação com NUL = %d %v", st, e)
	}
}

// O responsável conferido some (aqui: a porta diz que existe, mas é do B): a FK vira 404 com o título do campo.
func TestTarefas_FKViraVinculo(t *testing.T) {
	m := novaMesa(t)
	ctx := t.Context()
	todos := Donos{Nomes: func(_ context.Context, _ pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		out := map[pgtype.UUID]string{}
		for _, id := range ids {
			out[id] = "fantasma"
		}
		return out, nil
	}}
	quem := sessao.Identidade{TenantID: m.tenant["a"], UsuarioID: m.usuario["a"]}
	n := Nova{Descricao: "x", Prioridade: "media", ResponsavelID: m.usuario["b"]}
	if _, err := Criar(ctx, m.pool, todos, quem, n); !ehVinculo(err, tituloResponsavel) {
		t.Errorf("criar com responsável do B = %v, quero ErrVinculo do responsável", err)
	}
	id := m.nova(t, "a", `{"descricao":"ok"}`)
	var tid pgtype.UUID
	if err := tid.Scan(id); err != nil {
		t.Fatal(err)
	}
	e := Edicao{Campos: db.EditarTarefaParams{MudarResponsavel: true, ResponsavelID: m.usuario["b"]}}
	if _, err := Editar(ctx, m.pool, todos, quem, tid, e); !ehVinculo(err, tituloResponsavel) {
		t.Errorf("editar com responsável do B = %v, quero ErrVinculo do responsável", err)
	}
}

func ehVinculo(err error, titulo string) bool {
	v, ok := errors.AsType[*ErrVinculo](err)
	return ok && v.Titulo == titulo
}

func TestTarefas_TotalAlemDaUltimaPagina(t *testing.T) {
	m := novaMesa(t)
	for range 3 {
		m.nova(t, "a", `{"descricao":"t","prazo":"`+time.Now().Add(time.Hour).UTC().Format(time.RFC3339)+`"}`)
	}
	st, p := m.pedir(t, "a", http.MethodGet, "/v1/tarefas?pagina=2", ``)
	if st != http.StatusOK || p["total"] != float64(3) || len(p["itens"].([]any)) != 0 {
		t.Errorf("página 2 = %d %v, quero itens vazios e total 3", st, p)
	}
}
