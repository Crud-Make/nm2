package funil

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/funil/internal/db"
)

// EtapaContada é uma etapa ligada com quantos leads estão nela (spec 049-A, item 4).
type EtapaContada struct {
	ID         string `json:"id"`
	Nome       string `json:"nome"`
	Quantidade int64  `json:"quantidade"`
}

// ContagemPorEtapa conta os leads das etapas ligadas, na ordem do tenant, com a mesma conta do quadro (spec 036).
func ContagemPorEtapa(ctx context.Context, b Banco, tenant pgtype.UUID) ([]EtapaContada, error) {
	etapas, err := Etapas(ctx, b, tenant)
	if err != nil {
		return nil, err
	}
	totais, err := db.New(b).ContarPorEtapa(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("contar por etapa: %w", err)
	}
	porEtapa := make(map[string]int64, len(totais))
	for _, t := range totais {
		porEtapa[t.EtapaID.String()] = t.Total
	}
	out := []EtapaContada{}
	for _, e := range etapas {
		if e.Ativa {
			out = append(out, EtapaContada{ID: e.ID, Nome: e.Rotulo, Quantidade: porEtapa[e.ID]})
		}
	}
	return out, nil
}

// ContarSemTriagem é o total da fila de triagem (spec 036-B), com os mesmos filtros da fila.
func ContarSemTriagem(ctx context.Context, b Banco, tenant pgtype.UUID) (int64, error) {
	n, err := db.New(b).ContarFilaTriagem(ctx, tenant)
	if err != nil {
		return 0, fmt.Errorf("contar fila de triagem: %w", err)
	}
	return n, nil
}
