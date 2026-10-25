package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// IniciarLead abre a conversa de um lead que chegou por formulário. Com motivo, ela já nasce em "Precisa de você".
func IniciarLead(ctx context.Context, tx pgx.Tx, tenantID, contatoID pgtype.UUID, canal, previa, motivo, origem string) (pgtype.UUID, error) {
	q := db.New(tx)
	id, err := q.IniciarConversaDeLead(ctx, db.IniciarConversaDeLeadParams{
		TenantID: tenantID, ContatoID: contatoID, Canal: canal, Previa: recortar(previa, 100), Origem: pgtype.Text{String: origem, Valid: origem != ""},
	})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("iniciar conversa do lead: %w", err)
	}
	if motivo != "" {
		ids, err := q.PassarAoHumano(ctx, db.PassarAoHumanoParams{
			Motivo: pgtype.Text{String: motivo, Valid: true}, TenantID: tenantID, ContatoID: contatoID, Canal: canal,
		})
		if err != nil {
			return pgtype.UUID{}, fmt.Errorf("passar lead ao humano: %w", err)
		}
		if err := abrirAguardando(ctx, tx, tenantID, ids); err != nil {
			return pgtype.UUID{}, err
		}
	}
	err = q.AvisarConversa(ctx, db.AvisarConversaParams{TenantID: tenantID, ConversaID: id, Tipo: AvisoMensagemNova})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("avisar lead: %w", err)
	}
	return id, nil
}
