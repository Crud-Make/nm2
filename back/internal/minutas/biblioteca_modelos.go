package minutas

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// modeloNaBiblioteca põe o modelo novo na pasta "Modelos de peça" do escritório, na transação do modelo (spec 056,
// item 21 e cenário 29): o modelo continua em modelos_peca e aparece também na Biblioteca.
func modeloNaBiblioteca(ctx context.Context, q *db.Queries, m db.ModelosPeca) error {
	pasta, err := q.GarantirPastaModelos(ctx, m.TenantID)
	if errors.Is(err, pgx.ErrNoRows) { // outro cadastro criou a pasta ao mesmo tempo: agora ela já existe
		pasta, err = q.GarantirPastaModelos(ctx, m.TenantID)
	}
	if err != nil {
		return fmt.Errorf("pasta dos modelos: %w", err)
	}
	err = q.CriarItemModeloBiblioteca(ctx, db.CriarItemModeloBibliotecaParams{TenantID: m.TenantID, PastaID: pasta, ModeloID: m.ID, Nome: m.Nome})
	if err != nil {
		return fmt.Errorf("modelo na biblioteca: %w", err)
	}
	return nil
}
