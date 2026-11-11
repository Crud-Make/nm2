package automacao

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
)

const sufixoCopia = " (cópia)"

// Duplicar cria "<nome> (cópia)" pausada, com o mesmo gatilho, condições e ações.
func (m *Modulo) Duplicar(ctx context.Context, tenantID, usuarioID, id pgtype.UUID) (Regra, error) {
	original, err := ver(ctx, db.New(m.pool), tenantID, id)
	if err != nil {
		return Regra{}, err
	}
	novo, err := db.New(m.pool).DuplicarRegra(ctx, db.DuplicarRegraParams{
		Nome: nomeDaCopia(original.Nome), AlteradaPor: usuarioID, TenantID: tenantID, ID: id,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Regra{}, ErrNaoEncontrada
	}
	if err != nil {
		return Regra{}, fmt.Errorf("duplicar regra: %w", err)
	}
	return m.Ver(ctx, tenantID, novo)
}

// nomeDaCopia corta o nome para a cópia caber nos 80 caracteres.
func nomeDaCopia(nome string) string {
	r := []rune(nome)
	if limite := 80 - len([]rune(sufixoCopia)); len(r) > limite {
		r = r[:limite]
	}
	return string(r) + sufixoCopia
}
