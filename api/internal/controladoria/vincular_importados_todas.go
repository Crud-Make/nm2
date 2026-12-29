package controladoria

import (
	"context"
	"fmt"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
)

// VincularImportadosDeTodas roda o VincularImportados, pelo Caco, em todas as pastas ativas de todos os tenants;
// devolve quantas pastas leu e quantos arquivos ligou.
func VincularImportadosDeTodas(ctx context.Context, b Transacional) (pastas int, vinculados int64, err error) {
	ativas, err := db.New(b).ListarPastasAtivas(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("listar pastas: %w", err)
	}
	for _, p := range ativas {
		n, err := VincularImportados(ctx, b, p.TenantID, p.ID, Autor{Caco: true})
		if err != nil {
			return 0, 0, err
		}
		vinculados += n
	}
	return len(ativas), vinculados, nil
}
