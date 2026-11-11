package instagram

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
)

// refCanal é o ref_tipo do aviso de queda: o destino é a tela Conexões.
const refCanal = "canal_instagram"

// abrirQueda põe na Central, crítico, o canal que caiu (spec 013, item 15), na transação da queda.
func abrirQueda(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, canais []pgtype.UUID) error {
	novos := make([]aviso.Novo, len(canais))
	for i, id := range canais {
		novos[i] = aviso.Novo{
			TenantID: tenantID, Tipo: aviso.ConexaoCaiu, Gravidade: aviso.Critico,
			Titulo: "Conexão do Instagram caiu", Corpo: "A Meta recusou o token. Reconecte em Conexões.",
			RefTipo: refCanal, RefID: id,
		}
	}
	if err := aviso.AbrirLote(ctx, tx, novos); err != nil {
		return fmt.Errorf("aviso de queda do instagram: %w", err)
	}
	return nil
}

// resolverQueda fecha o aviso quando o token novo é gravado.
func resolverQueda(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, canais []pgtype.UUID) error {
	if err := aviso.ResolverLote(ctx, tx, tenantID, aviso.ConexaoCaiu, canais); err != nil {
		return fmt.Errorf("resolver aviso de queda do instagram: %w", err)
	}
	return nil
}
