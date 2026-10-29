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

// TrocarLote é o Trocar de vários avisos do mesmo tipo numa ida ao banco para resolver e outra para abrir.
func TrocarLote(ctx context.Context, d DBTX, tipo Tipo, novos []Novo) error {
	if len(novos) == 0 {
		return nil
	}
	p := db.ResolverOutrosPorRefsParams{Tipo: string(tipo)}
	for _, n := range novos {
		if n.Tipo != tipo {
			return ErrTipoInvalido
		}
		p.TenantIds = append(p.TenantIds, n.TenantID)
		p.RefIds = append(p.RefIds, n.RefID)
		p.Titulos = append(p.Titulos, n.Titulo)
	}
	r, err := db.New(d).ResolverOutrosPorRefs(ctx, p)
	if err != nil {
		return fmt.Errorf("trocar avisos em lote: %w", err)
	}
	if r > 0 {
		slog.InfoContext(ctx, "aviso.resolvido.v1", "tipo", tipo, "automatico", true, "quantidade", r)
	}
	return AbrirLote(ctx, d, novos)
}
