package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// pastaDoTenant e anexoDoTenant dão 404 ao recurso de outro escritório antes de ler o corpo (gate entre tenants).
func pastaDoTenant(ctx context.Context, b Banco, tenant, cliente pgtype.UUID) error {
	ativa, err := db.New(b).PastaAtiva(ctx, db.PastaAtivaParams{TenantID: tenant, ID: cliente})
	if err != nil {
		return fmt.Errorf("conferir pasta: %w", err)
	}
	if !ativa {
		return ErrClienteNaoEncontrado
	}
	return nil
}

func anexoDoTenant(ctx context.Context, b Banco, tenant, id pgtype.UUID) error {
	_, err := db.New(b).MidiaDoAnexo(ctx, db.MidiaDoAnexoParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrAnexoNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("conferir anexo: %w", err)
	}
	return nil
}

func falharAnexo(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrClienteNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
	case errors.Is(err, ErrAnexoNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloAnexoAusente)
	default:
		falhar(w, r, "conferir dono do anexo", err)
	}
}
