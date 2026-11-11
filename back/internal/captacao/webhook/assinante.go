package webhook

import (
	"context"

	"github.com/jackc/pgx/v5"

	barramento "github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Assinante leva o evento do barramento ao webhook de saída (spec 043, cenário 5); roda na transação de quem
// publicou. O corpo vem do Extra, em memória: o evento gravado só tem ids.
func Assinante(e Evento) barramento.NaTransacao {
	return func(ctx context.Context, tx pgx.Tx, r barramento.Recebido) error {
		return Emitir(ctx, tx, r.TenantID, e, Fato{Chave: r.Chave, Dados: r.Extra})
	}
}
