package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// ItemLixeira é o schema ItemLixeira: sem "quem apagou", que o banco não guarda.
type ItemLixeira struct {
	Tipo          string    `json:"tipo"`
	ID            string    `json:"id"`
	Nome          string    `json:"nome"`
	ApagadoEm     time.Time `json:"apagadoEm"`
	DiasRestantes int       `json:"diasRestantes"`
}

// ListarLixeira devolve espaços, pastas, listas e campos apagados há até 30 dias (spec 055-A2, A DEFINIR 6); o que
// está dentro de um nó também apagado volta com ele e não aparece à parte.
func ListarLixeira(ctx context.Context, b Banco, tenant pgtype.UUID, agora time.Time) ([]ItemLixeira, error) {
	rows, err := db.New(b).ListarLixeira(ctx, db.ListarLixeiraParams{TenantID: tenant,
		Desde: pgtype.Timestamptz{Time: prazoDaLixeira(agora), Valid: true}})
	if err != nil {
		return nil, fmt.Errorf("listar lixeira: %w", err)
	}
	itens := make([]ItemLixeira, 0, len(rows))
	for _, r := range rows {
		itens = append(itens, ItemLixeira{Tipo: r.Tipo, ID: r.ID.String(), Nome: r.Nome, ApagadoEm: r.ApagadoEm.Time,
			DiasRestantes: diasRestantes(r.ApagadoEm.Time, agora)})
	}
	return itens, nil
}

// diasRestantes é 30 menos os dias inteiros desde que apagou, nunca negativo.
func diasRestantes(apagadoEm, agora time.Time) int {
	return max(0, diasNaLixeira-int(agora.Sub(apagadoEm)/(24*time.Hour)))
}
