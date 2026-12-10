package processo

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// caixaLida é a caixa de movimentação como a leitura precisa: o id e se está ligada.
type caixaLida struct {
	id    pgtype.UUID
	ativa bool
}

// lerCaixas devolve as caixas do escritório pelo e-mail de origem (minúsculo).
func lerCaixas(ctx context.Context, b db.DBTX, tenantID pgtype.UUID) (map[string]caixaLida, error) {
	linhas, err := db.New(b).CaixasDoEscritorio(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("ler caixas de movimentação: %w", err)
	}
	caixas := make(map[string]caixaLida, len(linhas))
	for _, l := range linhas {
		caixas[l.EmailOrigem] = caixaLida{id: l.ID, ativa: l.Ativa}
	}
	return caixas, nil
}

// caixaDoRemetente: o encaminhamento chega com o remetente = e-mail da caixa (NM ONE, ComoLigarOEmail.tsx).
// Remetente sem caixa segue aceito sem dono (aviso direto do tribunal); caixa desligada é ignorada.
func caixaDoRemetente(caixas map[string]caixaLida, remetente string) (pgtype.UUID, bool) {
	c, ok := caixas[strings.ToLower(strings.TrimSpace(remetente))]
	if !ok {
		return pgtype.UUID{}, true
	}
	return c.id, c.ativa
}
