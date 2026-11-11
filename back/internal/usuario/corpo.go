package usuario

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const corpoMaxConvite = 4096

// recusarGrande devolve 413 antes da sessão e do limite: corpo que não serve não gasta consulta nem vaga.
func recusarGrande(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxConvite {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo acima de 4 KB")
			return
		}
		h(w, r)
	}
}

// lerJSON lê o corpo inteiro com teto de 4 KB e decodifica em destino; falhou, já respondeu.
func lerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	bruto, err := io.ReadAll(http.MaxBytesReader(w, r.Body, corpoMaxConvite))
	var grande *http.MaxBytesError
	switch {
	case errors.As(err, &grande):
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo acima de 4 KB")
		return false
	case err != nil:
		sessao.Problema(w, http.StatusBadRequest, "corpo ilegivel")
		return false
	case json.Unmarshal(bruto, destino) != nil:
		sessao.Problema(w, http.StatusBadRequest, "json invalido")
		return false
	}
	return true
}
