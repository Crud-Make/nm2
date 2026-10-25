package whatsapp

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso"
)

// refCanal é o ref_tipo do aviso de queda: o destino é a tela Conexões.
const refCanal = "canal_whatsapp"

// abrirQueda põe na Central, crítico, o canal que caiu (spec 013, item 15), na transação da queda.
func abrirQueda(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, canais []pgtype.UUID) error {
	for _, id := range canais {
		err := aviso.Abrir(ctx, tx, aviso.Novo{
			TenantID: tenantID, Tipo: aviso.ConexaoCaiu, Gravidade: aviso.Critico,
			Titulo: "Conexão do WhatsApp caiu", Corpo: "A Meta recusou o token. Reconecte em Conexões.",
			RefTipo: refCanal, RefID: id,
		})
		if err != nil {
			return fmt.Errorf("aviso de queda do whatsapp: %w", err)
		}
	}
	return nil
}

// resolverQueda fecha o aviso quando o token novo é gravado.
func resolverQueda(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, canais []pgtype.UUID) error {
	for _, id := range canais {
		if err := aviso.Resolver(ctx, tx, tenantID, aviso.ConexaoCaiu, id); err != nil {
			return fmt.Errorf("resolver aviso de queda do whatsapp: %w", err)
		}
	}
	return nil
}

// avisarRecusa abre o aviso do template recusado pela Meta (spec 013, item 17) ou o fecha quando a recusa some.
func avisarRecusa(ctx context.Context, tx pgx.Tx, tenantID, templateID pgtype.UUID, recusado bool) error {
	if !recusado {
		if err := aviso.Resolver(ctx, tx, tenantID, aviso.TemplateReprovado, templateID); err != nil {
			return fmt.Errorf("resolver aviso do template: %w", err)
		}
		return nil
	}
	err := aviso.Abrir(ctx, tx, aviso.Novo{
		TenantID: tenantID, Tipo: aviso.TemplateReprovado, Gravidade: aviso.Atencao,
		Titulo: "Template reprovado pela Meta", Corpo: "Veja o motivo em Templates e crie outro.",
		RefTipo: "template", RefID: templateID,
	})
	if err != nil {
		return fmt.Errorf("aviso do template reprovado: %w", err)
	}
	return nil
}
