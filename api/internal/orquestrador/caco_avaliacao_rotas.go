package orquestrador

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// RotasAvaliacao entrega PUT /v1/caco/mensagens/{id}/avaliacao: o 👍/👎 numa resposta do Caco.
func (n *Interno) RotasAvaliacao(v sessao.Validador) []rota.Rota {
	return []rota.Rota{{Metodo: http.MethodPut, Caminho: "/v1/caco/mensagens/{id}/avaliacao",
		Handler: limitarCorpo(2048, sessao.Proteger(v, sessao.Atendente, limite.Novo(60, time.Minute), n.avaliarHTTP))}}
}

func (n *Interno) avaliarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaProposta(w, r)
	if !ok {
		return
	}
	var c struct {
		Nota   int16  `json:"nota"`
		Motivo string `json:"motivo"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		recusarCorpo(w, err)
		return
	}
	c.Motivo = strings.TrimSpace(c.Motivo)
	if c.Nota != 1 && c.Nota != -1 {
		sessao.Problema(w, http.StatusBadRequest, "nota deve ser 1 ou -1")
		return
	}
	if utf8.RuneCountInString(c.Motivo) > motivoMaxAvaliacao {
		sessao.Problema(w, http.StatusBadRequest, "motivo deve ter até 300 caracteres")
		return
	}
	if c.Nota > 0 {
		c.Motivo = ""
	}
	quem, _ := sessao.Ler(r.Context())
	a, err := n.AvaliarResposta(r.Context(), quem, id, c.Nota, c.Motivo)
	responderInterna(w, r, a, err)
}
