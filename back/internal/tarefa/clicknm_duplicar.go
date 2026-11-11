package tarefa

import (
	"context"
	"net/http"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

const sufixoCopia = " (cópia)"

// DuplicarTarefa cria a cópia na mesma lista, no primeiro não iniciado, com "(cópia)" no nome; checklists e filhas
// diretas vão junto se pedidos (spec 055, item 22). A mesma chave devolve a cópia já feita.
func DuplicarTarefa(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID, subtarefas, checklists bool, chave string) (Tarefa, error) {
	var nova pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		if _, err := tarefaVisivel(ctx, tx, quem, id); err != nil {
			return err
		}
		t, err := travarLinha(ctx, tx, quem.TenantID, id)
		if err != nil {
			return err
		}
		var criada bool
		if nova, criada, err = copiarTarefa(ctx, tx, quem, t, nomeDaCopia(t.Descricao), t.TarefaPaiID, chave); err != nil || !criada {
			return err
		}
		if checklists {
			if err := copiarChecklists(ctx, tx, quem.TenantID, id, nova); err != nil {
				return err
			}
		}
		if subtarefas {
			if err := copiarSubtarefas(ctx, tx, quem, id, nova, pgtype.UUID{}); err != nil {
				return err
			}
		}
		return avisarSeNaLista(ctx, db.New(tx), quem.TenantID, t.ListaID)
	})
	if err != nil {
		return Tarefa{}, err
	}
	return Ver(ctx, b, quem.TenantID, nova)
}

// nomeDaCopia acrescenta o sufixo sem passar dos 500 caracteres do nome.
func nomeDaCopia(nome string) string {
	r := []rune(nome)
	if limite := 500 - utf8.RuneCountInString(sufixoCopia); len(r) > limite {
		r = r[:limite]
	}
	return string(r) + sufixoCopia
}

func duplicarHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chave, ok := chaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		id, ok := tarefaDoCaminho(w, r, b)
		if !ok {
			return
		}
		c := struct {
			Subtarefas bool `json:"subtarefas"`
			Checklists bool `json:"checklists"`
		}{Checklists: true}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := DuplicarTarefa(r.Context(), b, quem, id, c.Subtarefas, c.Checklists, idOuVazio(chave))
		if err != nil {
			falhar(w, r, "duplicar tarefa", err)
			return
		}
		responder(w, http.StatusCreated, t)
	}
}
