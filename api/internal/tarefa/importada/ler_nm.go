package importada

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// lerPeloIDNoNM lê a tarefa pelo ID dela no NM, o do link da tela (spec 115, item 14c): a que nasceu aqui volta com o que o
// NM tem; a importada, também com o texto do acervo. A que quem pede não vê é não encontrada, sem dizer o ID do ClickUp dela.
func lerPeloIDNoNM(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, id pgtype.UUID) (PorID, error) {
	nm, err := tarefasNoNM(ctx, pool, quem, db.TarefasImportadasPorIDParams{TenantID: quem.TenantID, IDNoNm: id})
	if err != nil {
		return PorID{}, err
	}
	if len(nm) == 0 {
		return PorID{}, acervo.ErrTarefaNaoEncontrada
	}
	r := PorID{NoNM: nm, Avisos: []string{}}
	externo, err := db.New(pool).IDClickUpDaTarefa(ctx, db.IDClickUpDaTarefaParams{TenantID: quem.TenantID, ID: id})
	if err != nil {
		return PorID{}, fmt.Errorf("ID do ClickUp da tarefa: %w", err)
	}
	if externo == "" {
		return r, nil
	}
	r.ID, r.LinkClickUp = externo, linkNoClickUp+externo
	if r.Avisos, err = avisosDoHistorico(ctx, pool, quem.TenantID, nm); err != nil {
		return PorID{}, err
	}
	r.NoAcervo, err = textosNoAcervo(ctx, pool, quem.TenantID, externo, false)
	return r, err
}
