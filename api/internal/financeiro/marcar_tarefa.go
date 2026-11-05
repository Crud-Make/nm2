package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// MarcarTarefa muda só concluida (item 20): o responsável ou um admin marca; tarefa sem dono, só admin.
func MarcarTarefa(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID, concluida bool) (Tarefa, error) {
	q := db.New(b)
	dono, err := q.ResponsavelDaTarefa(ctx, db.ResponsavelDaTarefaParams{TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Tarefa{}, ErrTarefaNaoEncontrada
	}
	if err != nil {
		return Tarefa{}, fmt.Errorf("responsável da tarefa: %w", err)
	}
	if !quem.Papel.Alcanca(sessao.Admin) && (!dono.Valid || dono != quem.UsuarioID) {
		return Tarefa{}, ErrSoResponsavel
	}
	l, err := q.MarcarTarefa(ctx, db.MarcarTarefaParams{TenantID: quem.TenantID, ID: id, Concluida: concluida})
	if errors.Is(err, pgx.ErrNoRows) {
		return Tarefa{}, ErrTarefaNaoEncontrada // apagada entre a leitura e a marca
	}
	if err != nil {
		return Tarefa{}, fmt.Errorf("marcar tarefa: %w", err)
	}
	return Tarefa{ID: id.String(), Concluida: l.Concluida, ConcluidaEm: instante(l.ConcluidaEm)}, nil
}

func marcarTarefaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, "Tarefa não encontrada")
		if !ok {
			return
		}
		var corpo struct {
			Concluida *bool `json:"concluida"`
		}
		if err := lerCorpo(r, &corpo); err != nil {
			recusarCorpo(w, err)
			return
		}
		if corpo.Concluida == nil {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Informe se a tarefa está concluída")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := MarcarTarefa(r.Context(), b, quem, id, *corpo.Concluida)
		if err != nil {
			falhar(w, r, "marcar tarefa", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"id": t.ID, "concluida": t.Concluida, "concluidaEm": t.ConcluidaEm})
	}
}
