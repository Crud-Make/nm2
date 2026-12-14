package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// RenomearAnexo troca o nome mostrado e, quando mudarTipo, o tipo da lista tipo_documento (vazio tira o tipo);
// nome vazio e tipo desligado são recusados (spec 031-D, cenário 30; spec 074, cenário 5).
func RenomearAnexo(ctx context.Context, b Banco, tenant, id pgtype.UUID, nome string, mudarTipo bool, tipo string) error {
	nome = strings.TrimSpace(nome)
	if nome == "" || len(nome) > 255 {
		return ErrNomeVazio
	}
	if mudarTipo {
		if err := tipoDocumentoAtivo(ctx, b, tenant, tipo); err != nil {
			return err
		}
	}
	n, err := db.New(b).RenomearAnexo(ctx, db.RenomearAnexoParams{TenantID: tenant, ID: id, Nome: nome,
		MudarTipo: mudarTipo, Tipo: textoOuNulo(tipo)})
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
			Tipo campo  `json:"tipo"`
		}
		if err := lerCorpo(r, &corpo); err != nil {
			recusarCorpo(w, err, "corpo invalido")
			return
		}
		err := RenomearAnexo(r.Context(), b, tenant, id, corpo.Nome, corpo.Tipo.presente, corpo.Tipo.valor)
		switch {
		case errors.Is(err, ErrNomeVazio):
			sessao.Problema(w, http.StatusUnprocessableEntity, "O nome não pode ficar vazio")
		case errors.Is(err, ErrTipoDocumento):
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloTipoDocumento)
		case errors.Is(err, ErrAnexoNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloAnexoAusente)
		case err != nil:
			falhar(w, r, "renomear anexo", err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
