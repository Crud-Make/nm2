package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// RenomearAnexo troca só o nome mostrado; nome vazio é recusado (spec 031-D, cenário 30).
func RenomearAnexo(ctx context.Context, b Banco, tenant, id pgtype.UUID, nome string) error {
	nome = strings.TrimSpace(nome)
	if nome == "" || len(nome) > 255 {
		return ErrNomeVazio
	}
	n, err := db.New(b).RenomearAnexo(ctx, db.RenomearAnexoParams{TenantID: tenant, ID: id, Nome: nome})
	if err != nil {
		return fmt.Errorf("renomear anexo: %w", err)
	}
	if n == 0 {
		return ErrAnexoNaoEncontrado
	}
	return nil
}

func renomearAnexoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloAnexoAusente)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if err := anexoDoTenant(r.Context(), b, tenant, id); err != nil {
			falharAnexo(w, r, err)
			return
		}
		var corpo struct {
			Nome string `json:"nome"`
		}
		if err := lerCorpo(r, &corpo); err != nil {
			recusarCorpo(w, err, "corpo invalido")
			return
		}
		err := RenomearAnexo(r.Context(), b, tenant, id, corpo.Nome)
		switch {
		case errors.Is(err, ErrNomeVazio):
			sessao.Problema(w, http.StatusUnprocessableEntity, "O nome não pode ficar vazio")
		case errors.Is(err, ErrAnexoNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloAnexoAusente)
		case err != nil:
			falhar(w, r, "renomear anexo", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
