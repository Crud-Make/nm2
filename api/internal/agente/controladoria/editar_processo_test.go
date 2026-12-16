package controladoria

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func (f *portaFalsa) EditarCampo(context.Context, sessao.Identidade, pgtype.UUID, string, string, string, bool) (string, error) {
	return "editado", nil
}
