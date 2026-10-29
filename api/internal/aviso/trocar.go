package aviso

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/aviso/internal/db"
)

// Trocar abre o aviso no lugar do aberto de mesmo tipo e ref com outro título; com o mesmo título, não duplica.
func Trocar(ctx context.Context, d DBTX, n Novo) error {
	if !n.Tipo.valido() {
		return ErrTipoInvalido
	}
	r, err := db.New(d).ResolverOutroPorRef(ctx, db.ResolverOutroPorRefParams{
		TenantID: n.TenantID, Tipo: string(n.Tipo), RefID: n.RefID, Titulo: n.Titulo,
	})
	if err != nil {
		return fmt.Errorf("trocar aviso: %w", err)
	}
	if r > 0 {
		slog.InfoContext(ctx, "aviso.resolvido.v1", "tipo", n.Tipo, "automatico", true)
	}
	return Abrir(ctx, d, n)
}
