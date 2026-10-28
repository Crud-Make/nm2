package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxSigilo é o x-limites do PATCH /v1/documentos-minuta/{id}.
const corpoMaxSigilo = 1024

// MarcarSigilo marca ou desmarca o PDF do processo como sigiloso (item 15); outro tipo ou outro tenant dá ErrNaoEncontrada.
func (a *Arquivos) MarcarSigilo(ctx context.Context, tenant, id pgtype.UUID, sigiloso bool) (db.ArquivoMinuta, error) {
	arq, err := db.New(a.pool).MarcarSigiloDocumento(ctx, db.MarcarSigiloDocumentoParams{TenantID: tenant, ID: id, Sigiloso: sigiloso})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.ArquivoMinuta{}, ErrNaoEncontrada
	}
	if err != nil {
		return db.ArquivoMinuta{}, fmt.Errorf("marcar sigilo: %w", err)
	}
	slog.InfoContext(ctx, "documento sigilo", "tenant_id", tenant.String(), "arquivo_id", id.String(), "sigiloso", sigiloso)
	return arq, nil
}

func (a *Arquivos) marcarSigilo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	var c struct {
		Sigiloso *bool `json:"sigiloso"`
	}
	if !lerJSON(w, r, &c) {
		return
	}
	if c.Sigiloso == nil {
		sessao.Problema(w, http.StatusUnprocessableEntity, "sigiloso obrigatorio")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	arq, err := a.MarcarSigilo(r.Context(), tenant, id, *c.Sigiloso)
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, "documento nao encontrado")
		return
	}
	if err != nil {
		erroInternoArquivo(w, r, "marcar sigilo", err)
		return
	}
	escreverJSONArquivos(w, http.StatusOK, paraJSON(arq))
}
