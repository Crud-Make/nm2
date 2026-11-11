package financeiro

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Imagens serve o arquivo da mídia da mensagem (o módulo midia): só pela sessão, nunca por link público.
type Imagens interface {
	ServirDaMensagem(w http.ResponseWriter, r *http.Request, tenant, mensagem pgtype.UUID)
}

// imagemComprovanteHTTP é o GET /v1/comprovantes/{id}/imagem: a imagem com dado bancário só para a pessoa na tela.
func imagemComprovanteHTTP(b Banco, img Imagens) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, "Comprovante não encontrado")
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		c, err := db.New(b).ImagemDoComprovante(r.Context(), db.ImagemDoComprovanteParams{TenantID: tenant, ID: id})
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			sessao.Problema(w, http.StatusNotFound, "Comprovante não encontrado")
		case err != nil:
			falhar(w, r, "imagem do comprovante", err)
		case !c.TemImagem:
			sessao.Problema(w, http.StatusNotFound, "A imagem deste comprovante não está mais disponível")
		default:
			img.ServirDaMensagem(w, r, tenant, c.MensagemID)
		}
	}
}
