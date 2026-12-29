package conhecimento

import (
	"context"
	"fmt"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// RelerSemTexto põe de novo na fila as fontes sem_texto, falhou e sem_credencial de todos os escritórios, para o PDF
// escaneado e a foto passarem pela leitura por IA (16/12/2026). Devolve quantas.
func (s *Servico) RelerSemTexto(ctx context.Context) (int, error) {
	fontes, err := db.New(s.pool).ListarSemLeitura(ctx)
	if err != nil {
		return 0, fmt.Errorf("listar sem_texto: %w", err)
	}
	for _, f := range fontes {
		if _, err := s.Reindexar(ctx, f.TenantID, f.ID); err != nil {
			return 0, fmt.Errorf("reindexar %s: %w", f.ID.String(), err)
		}
	}
	return len(fontes), nil
}
