package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/whatsapp/internal/db"
)

// ErrTemplateNaoEncontrado vira 404; também é o template de outro escritório.
var ErrTemplateNaoEncontrado = errors.New("template não encontrado")

// Apagar tira só esta variante na Meta (hsm_id + nome: sem o hsm_id a Meta apaga todos os idiomas do nome) e do espelho.
func (t *Templates) Apagar(ctx context.Context, tenantID, id pgtype.UUID) error {
	q := db.New(t.pool)
	l, err := q.TemplatePorID(ctx, db.TemplatePorIDParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTemplateNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("template por id: %w", err)
	}
	conta, err := t.envio.conta(ctx, tenantID)
	if err != nil {
		return err
	}
	consulta := url.Values{"hsm_id": {l.MetaID}, "name": {l.Nome}}
	var resp struct {
		Success bool `json:"success"`
	}
	if err := t.envio.graph(ctx, tenantID, conta, "DELETE", "/message_templates", consulta, nil, &resp); err != nil {
		return traduzirRecusa(err)
	}
	return pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) error {
		if _, err := db.New(tx).ApagarTemplate(ctx, db.ApagarTemplateParams{TenantID: tenantID, ID: id}); err != nil {
			return fmt.Errorf("apagar template do espelho: %w", err)
		}
		return avisarRecusas(ctx, tx, tenantID, nil, []pgtype.UUID{id})
	})
}
