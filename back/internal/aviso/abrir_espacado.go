package aviso

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso/internal/db"
)

// AbrirEspacado é o Abrir que também descarta o aviso se um igual nasceu há menos de intervalo, mesmo já resolvido:
// falha repetida não enche a Central.
func AbrirEspacado(ctx context.Context, d DBTX, n Novo, intervalo time.Duration) error {
	if !n.Tipo.valido() || !slices.Contains(gravidades, n.Gravidade) {
		return ErrTipoInvalido
	}
	criados, err := db.New(d).AbrirAvisoEspacado(ctx, db.AbrirAvisoEspacadoParams{
		TenantID:  n.TenantID,
		Tipo:      string(n.Tipo),
		Gravidade: string(n.Gravidade),
		Titulo:    n.Titulo,
		Corpo:     n.Corpo,
		RefTipo:   pgtype.Text{String: n.RefTipo, Valid: n.RefTipo != ""},
		RefID:     n.RefID,
		Intervalo: pgtype.Interval{Microseconds: intervalo.Microseconds(), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("abrir aviso espaçado: %w", err)
	}
	if criados > 0 {
		slog.InfoContext(ctx, "aviso.aberto.v1", "tipo", n.Tipo, "gravidade", n.Gravidade)
	}
	return nil
}
