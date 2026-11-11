package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// completarLoteMalaDireta põe no lote as colunas, a planilha e as linhas gravadas ao criar; a mala direta não tem
// minutas. A planilha apagada deixa o lote sem ela (as linhas já guardam os valores).
func (m *Modulo) completarLoteMalaDireta(ctx context.Context, l db.LoteMinuta, saida *Lote) error {
	saida.Colunas = l.Colunas
	if err := json.Unmarshal(l.Linhas, &saida.Linhas); err != nil {
		return fmt.Errorf("ler linhas da mala direta: %w", err)
	}
	arq, err := db.New(m.pool).AcharPlanilhaDoLote(ctx, db.AcharPlanilhaDoLoteParams{TenantID: l.TenantID, LoteID: l.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("achar planilha do lote: %w", err)
	}
	var pl planilhaLida
	if err := json.Unmarshal(arq.Planilha, &pl); err != nil {
		return fmt.Errorf("ler planilha do lote: %w", err)
	}
	p := planilhaJSON(db.AcharPlanilhaRow(arq), pl)
	saida.Planilha = &p
	return nil
}
