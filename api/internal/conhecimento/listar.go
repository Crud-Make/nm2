package conhecimento

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// Listar devolve (a restrita à direção só para a direção; a com áreas, para a direção e quem é delas) as fontes do tenant, a mais nova primeiro, com os trechos e a data da versão ativa.
func (s *Servico) Listar(ctx context.Context, tenant pgtype.UUID, arquivadas, direcao bool, areas []string) ([]Fonte, error) {
	linhas, err := db.New(s.pool).ListarFontes(ctx, db.ListarFontesParams{TenantID: tenant, IncluirArquivadas: arquivadas, Direcao: direcao, Areas: append([]string{}, areas...)})
	if err != nil {
		return nil, fmt.Errorf("listar fontes: %w", err)
	}
	fontes := make([]Fonte, 0, len(linhas))
	for _, l := range linhas {
		f := deFonte(db.FontesConhecimento{ID: l.ID, Nome: l.Nome, Tipo: l.Tipo, Estado: l.Estado, Motivo: l.Motivo,
			NomeArquivo: l.NomeArquivo, CriadaEm: l.CriadaEm, AtualizadaEm: l.AtualizadaEm, RestritaDirecao: l.RestritaDirecao, Areas: l.Areas})
		f.Trechos, f.IndexadaEm = l.Trechos, momento(l.IndexadaEm)
		fontes = append(fontes, f.comMarca(l.SituacaoAtual, l.Situacao, l.ValeAte))
	}
	return fontes, nil
}
