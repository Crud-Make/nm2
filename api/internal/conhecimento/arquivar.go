package conhecimento

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// Arquivar tira a fonte da busca na hora; repetir dá o mesmo resultado (cenário 11).
func (s *Servico) Arquivar(ctx context.Context, tenant, id pgtype.UUID) error {
	n, err := db.New(s.pool).ArquivarFonte(ctx, db.ArquivarFonteParams{TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("arquivar fonte: %w", err)
	}
	if n == 0 {
		_, err = lerFonte(ctx, s.pool, tenant, id) // já arquivada passa; inexistente ou de outro tenant é 404
		return err
	}
	return nil
}

// arquivarPelaTela recusa a fonte do ClickUp e a ligada à pasta de um cliente. A do Drive sai: a importação só a traz de
// volta se o arquivo mudar lá (spec 076).
func (s *Servico) arquivarPelaTela(ctx context.Context, tenant, id pgtype.UUID) error {
	atual, err := lerFonte(ctx, s.pool, tenant, id)
	if err != nil {
		return err
	}
	if atual.ClienteID.Valid || strings.HasPrefix(atual.Nome, "ClickUp · ") {
		return errImportada
	}
	return s.Arquivar(ctx, tenant, id)
}
