package chat

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// verCapaHTTP serve a imagem da capa a quem participa (item 9); sem capa ou de fora, 404 igual.
func verCapaHTTP(b Banco, arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
			return
		}
		c, err := capaDaConversa(r.Context(), b, quem, id)
		if err != nil {
			falhar(w, r, "ver capa", err)
			return
		}
		var midiaID pgtype.UUID
		if !c.CapaMidia.Valid || midiaID.Scan(c.CapaMidia.String) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloSemCapa)
			return
		}
		arq.ServirAvulsa(w, r, quem.TenantID, midiaID, false)
	}
}
