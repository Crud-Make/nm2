package conversa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// EntradaParaLer é uma mensagem de entrada que o bi ainda não leu (spec 039-B). Texto é o do cliente, ou o nome da
// mídia ("[foto]"); Nome é o do contato, só para o bi tarjar antes de mandar ao provedor.
type EntradaParaLer struct {
	ID, TenantID, ContatoID pgtype.UUID
	Texto, Nome             string
	EnviadaEm               time.Time
}

// EntradasParaOBI é a leitura declarada do job le-conversas: de todos os escritórios, das mais antigas, até limite,
// com no máximo porTenant de cada um.
func EntradasParaOBI(ctx context.Context, b Banco, porTenant int64, limite int32) ([]EntradaParaLer, error) {
	linhas, err := db.New(b).EntradasParaOBI(ctx, db.EntradasParaOBIParams{PorTenant: porTenant, Limite: limite})
	if err != nil {
		return nil, fmt.Errorf("entradas para o bi: %w", err)
	}
	out := make([]EntradaParaLer, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, EntradaParaLer{
			ID: l.ID, TenantID: l.TenantID, ContatoID: l.ContatoID, Nome: l.Nome,
			Texto: textoDoContexto(l.Tipo, l.Conteudo), EnviadaEm: l.EnviadaEm.Time,
		})
	}
	return out, nil
}
