package painel

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/painel/internal/db"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// detalharTarefas põe prioridade, cliente, CNJ do processo e área nas tarefas do painel (spec 072, cenários 5 e 6),
// numa consulta só, filtrada pelo tenant; a oculta para quem lê fica sem nada disso.
func detalharTarefas(ctx context.Context, b Banco, tenant pgtype.UUID, p *Juridico, r tarefa.ResumoDoPainel) error {
	ids := idsDasTarefas(r)
	if len(ids) == 0 {
		return nil
	}
	linhas, err := db.New(b).DetalhesDasTarefas(ctx, db.DetalhesDasTarefasParams{TenantID: tenant, Ids: ids})
	if err != nil {
		return fmt.Errorf("detalhes das tarefas: %w", err)
	}
	m := make(map[string]db.DetalhesDasTarefasRow, len(linhas))
	for _, l := range linhas {
		m[l.ID.String()] = l
	}
	for _, lista := range [][]TarefaDoPainel{p.MinhasPendentes, p.Tarefas} {
		for i := range lista {
			if d, ok := m[lista[i].TarefaID]; ok {
				aplicarDetalhes(&lista[i], d)
			}
		}
	}
	return nil
}

func aplicarDetalhes(t *TarefaDoPainel, d db.DetalhesDasTarefasRow) {
	t.Prioridade, t.NumeroProcesso, t.Area = d.Prioridade, d.NumeroProcesso, d.Area
	if d.ClienteID.Valid && d.ClienteNome != "" {
		t.Cliente = &Responsavel{ID: d.ClienteID.String(), Nome: d.ClienteNome}
	}
}

func idsDasTarefas(r tarefa.ResumoDoPainel) []pgtype.UUID {
	ids := make([]pgtype.UUID, 0, len(r.MinhasPendentes)+len(r.Lista))
	for _, t := range slices.Concat(r.MinhasPendentes, r.Lista) {
		if !t.Oculta {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

// responsaveisDasTarefas são os ids dos responsáveis da aba Lista, para buscar os nomes (só admin os vê).
func responsaveisDasTarefas(r tarefa.ResumoDoPainel) []pgtype.UUID {
	ids := []pgtype.UUID{}
	for _, t := range slices.Concat(r.MinhasPendentes, r.Lista) {
		if t.ResponsavelID.Valid {
			ids = append(ids, t.ResponsavelID)
		}
	}
	return ids
}

// nomearResponsaveis põe o responsável nas tarefas do admin; o atendente só vê as próprias e não recebe o campo.
func nomearResponsaveis(p *Juridico, r tarefa.ResumoDoPainel, m map[pgtype.UUID]string) {
	resp := make(map[string]pgtype.UUID, len(r.Lista)+len(r.MinhasPendentes))
	for _, t := range slices.Concat(r.MinhasPendentes, r.Lista) {
		resp[t.ID.String()] = t.ResponsavelID
	}
	for _, lista := range [][]TarefaDoPainel{p.MinhasPendentes, p.Tarefas} {
		for i := range lista {
			if id := resp[lista[i].TarefaID]; id.Valid && m[id] != "" {
				lista[i].Responsavel = &Responsavel{ID: id.String(), Nome: m[id]}
			}
		}
	}
}

// recebimentosAguardando é o número do "Painel do Escritório" (spec 072, cenário 5).
func recebimentosAguardando(ctx context.Context, b Banco, tenant pgtype.UUID) (*RecebimentosAguardando, error) {
	r, err := db.New(b).RecebimentosAguardando(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("recebimentos aguardando: %w", err)
	}
	return &RecebimentosAguardando{Total: r.Total, Centavos: r.Centavos}, nil
}
