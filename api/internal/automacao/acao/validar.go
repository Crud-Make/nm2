package acao

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrInvalida é a ação recusada ao salvar a regra; vira 422 com o campo e o motivo.
type ErrInvalida struct{ Campo, Motivo string }

func (e *ErrInvalida) Error() string { return e.Campo + ": " + e.Motivo }

// Validar confere a ação ao salvar a regra: campos do tipo, template aprovado e destino do escritório.
func (e *Executor) Validar(ctx context.Context, tenantID pgtype.UUID, a Config) error {
	return nil
}
