package whatsapp

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/whatsapp/internal/db"
)

// refCanal é o ref_tipo do aviso de queda: o destino é a tela Conexões.
const refCanal = "canal_whatsapp"

// abrirQueda põe na Central, crítico, o canal que caiu (spec 013, item 15), na transação da queda.
func abrirQueda(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, canais []pgtype.UUID) error {
	novos := make([]aviso.Novo, len(canais))
	for i, id := range canais {
		novos[i] = aviso.Novo{
			TenantID: tenantID, Tipo: aviso.ConexaoCaiu, Gravidade: aviso.Critico,
			Titulo: "Conexão do WhatsApp caiu", Corpo: "A Meta recusou o token. Reconecte em Conexões.",
			RefTipo: refCanal, RefID: id,
		}
	}
	if err := aviso.AbrirLote(ctx, tx, novos); err != nil {
		return fmt.Errorf("aviso de queda do whatsapp: %w", err)
	}
	return nil
}

// resolverQueda fecha o aviso quando o token novo é gravado.
func resolverQueda(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, canais []pgtype.UUID) error {
	if err := aviso.ResolverLote(ctx, tx, tenantID, aviso.ConexaoCaiu, canais); err != nil {
		return fmt.Errorf("resolver aviso de queda do whatsapp: %w", err)
	}
	return nil
}

// avisarRecusas abre o aviso dos templates recusados pela Meta (spec 013, item 17) e fecha o dos que deixaram de ser.
func avisarRecusas(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, recusados, demais []pgtype.UUID) error {
	novos := make([]aviso.Novo, len(recusados))
	for i, id := range recusados {
		novos[i] = aviso.Novo{
			TenantID: tenantID, Tipo: aviso.TemplateReprovado, Gravidade: aviso.Atencao,
			Titulo: "Template reprovado pela Meta", Corpo: "Veja o motivo em Templates e crie outro.",
			RefTipo: "template", RefID: id,
		}
	}
	if err := aviso.AbrirLote(ctx, tx, novos); err != nil {
		return fmt.Errorf("aviso do template reprovado: %w", err)
	}
	if err := aviso.ResolverLote(ctx, tx, tenantID, aviso.TemplateReprovado, demais); err != nil {
		return fmt.Errorf("resolver aviso do template: %w", err)
	}
	return nil
}

// separarRecusas divide as linhas gravadas entre recusadas e as demais.
func separarRecusas(linhas []db.GravarTemplateRow) (recusados, demais []pgtype.UUID) {
	for _, l := range linhas {
		if !l.ID.Valid {
			continue
		}
		if l.Situacao == "recusado" {
			recusados = append(recusados, l.ID)
		} else {
			demais = append(demais, l.ID)
		}
	}
	return recusados, demais
}
