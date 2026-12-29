package tempo

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// temposMax é o lista-max do GET de lançamentos.
const temposMax = 200

// ListarTempo devolve os lançamentos da tarefa, mais novos primeiro, com o cronômetro ativo (spec 055, item 48).
func ListarTempo(ctx context.Context, b tarefa.Banco, d tarefa.Donos, quem sessao.Identidade, tarefaID pgtype.UUID) ([]LancamentoTempo, error) {
	if _, err := tarefa.TarefaVisivel(ctx, b, quem, tarefaID); err != nil {
		return nil, err
	}
	ls, err := db.New(b).ListarTempoDaTarefa(ctx, db.ListarTempoDaTarefaParams{TenantID: quem.TenantID, TarefaID: tarefaID})
	if err != nil {
		return nil, fmt.Errorf("lançamentos da tarefa: %w", err)
	}
	ls = ls[:min(len(ls), temposMax)]
	nomes, ids := map[pgtype.UUID]string{}, []pgtype.UUID{}
	for _, l := range ls {
		nomes[l.UsuarioID] = l.UsuarioNome
		ids = append(ids, l.CriadoPor)
	}
	criadores, err := d.Nomes(ctx, quem.TenantID, tarefa.Validos(ids))
	if err != nil {
		return nil, fmt.Errorf("nomes de quem lançou: %w", err)
	}
	for id, nome := range criadores {
		nomes[id] = nome
	}
	out := make([]LancamentoTempo, 0, len(ls))
	for _, l := range ls {
		out = append(out, lancamentoDe(db.TempoLancamento{TenantID: l.TenantID, ID: l.ID, TarefaID: l.TarefaID,
			UsuarioID: l.UsuarioID, Inicio: l.Inicio, Fim: l.Fim, DuracaoSeg: l.DuracaoSeg, Faturavel: l.Faturavel,
			Notas: l.Notas, Tags: l.Tags, Origem: l.Origem, CriadoPor: l.CriadoPor, CriadoEm: l.CriadoEm}, nomes))
	}
	return out, nil
}

func listarTempoHTTP(b tarefa.Banco, d tarefa.Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefa.IDDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		ls, err := ListarTempo(r.Context(), b, d, quem, id)
		if err != nil {
			falharTempo(w, r, "listar tempo", err)
			return
		}
		tarefa.Responder(w, http.StatusOK, map[string][]LancamentoTempo{"itens": ls})
	}
}
