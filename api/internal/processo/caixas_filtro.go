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

// caixaDoRemetente: o encaminhamento chega com o remetente = e-mail da caixa (NM ONE, ComoLigarOEmail.tsx);
// o filtro do Gmail mantém o From do tribunal e deixa a caixa em X-Forwarded-For, por isso as demais origens.
// Remetente sem caixa segue aceito sem dono (aviso direto do tribunal); caixa desligada é ignorada.
func caixaDoRemetente(caixas map[string]caixaLida, origens ...string) (pgtype.UUID, bool) {
	for _, o := range origens {
		if c, ok := caixas[strings.ToLower(strings.TrimSpace(o))]; ok {
			return c.id, c.ativa
		}
	}
	return pgtype.UUID{}, true
}
