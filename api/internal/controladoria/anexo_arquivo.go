package controladoria

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// arquivoAnexoHTTP abre o anexo pela sessão e pelo tenant, nunca por link público (spec 031-D, cenário 31).
func arquivoAnexoHTTP(b Banco, arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloAnexoAusente)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		midiaID, err := db.New(b).MidiaDoAnexo(r.Context(), db.MidiaDoAnexoParams{TenantID: tenant, ID: id})
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			sessao.Problema(w, http.StatusNotFound, tituloAnexoAusente)
		case err != nil:
			falhar(w, r, "buscar anexo", err)
		default:
			// a importação troca o conteúdo sem mudar o endereço (spec 100, item 12): o navegador confere o ETag antes de usar
			// a cópia dele
			w.Header().Set("Cache-Control", "private, no-cache")
			arq.ServirAvulsa(w, r, tenant, midiaID, r.URL.Query().Get("baixar") == "true")
		}
	}
}
