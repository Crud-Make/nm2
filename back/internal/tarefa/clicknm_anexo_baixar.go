package tarefa

import (
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// baixarAnexoHTTP serve o arquivo pela sessão, com o tipo gravado e nosniff; o que a tela não mostra sai como download
// (a mídia decide pelo tipo, decisão 008).
func baixarAnexoHTTP(b Banco, arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := anexoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		a, err := anexoVisivel(r.Context(), b, quem, id)
		if err != nil {
			falharConversa(w, r, "baixar anexo", err)
			return
		}
		arq.ServirAvulsa(w, r, quem.TenantID, a.MidiaID, false)
	}
}
