package aviso

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"github.com/Crud-Make/nm2/back/internal/aviso/internal/db"
)

// AbrirLote abre vários avisos numa ida ao banco; repetidos, no lote ou já abertos, são descartados.
func AbrirLote(ctx context.Context, d DBTX, novos []Novo) error {
	var p db.AbrirAvisosParams
	for _, n := range novos {
		if !n.Tipo.valido() || !slices.Contains(gravidades, n.Gravidade) {
			return ErrTipoInvalido
		}
		p.TenantIds = append(p.TenantIds, n.TenantID)
		p.Tipos = append(p.Tipos, string(n.Tipo))
		p.Gravidades = append(p.Gravidades, string(n.Gravidade))
		p.Titulos = append(p.Titulos, n.Titulo)
		p.Corpos = append(p.Corpos, n.Corpo)
		p.RefTipos = append(p.RefTipos, n.RefTipo)
		p.RefIds = append(p.RefIds, n.RefID)
	}
	if len(novos) == 0 {
		return nil
	}
	criados, err := db.New(d).AbrirAvisos(ctx, p)
	if err != nil {
		return fmt.Errorf("abrir avisos em lote: %w", err)
	}
	if criados > 0 {
		slog.InfoContext(ctx, "aviso.aberto.v1", "tipo", novos[0].Tipo, "quantidade", criados)
	}
	return nil
}
