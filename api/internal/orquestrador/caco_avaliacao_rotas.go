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
func (a *Avaliacao) RotasAvaliacao(v sessao.Validador) []rota.Rota {
	return []rota.Rota{{Metodo: http.MethodPut, Caminho: "/v1/caco/mensagens/{id}/avaliacao",
		Handler: sessao.LimitarCorpo(16384, sessao.Proteger(v, sessao.Atendente, limite.Novo(60, time.Minute), a.avaliarHTTP))}}
}

func (a *Avaliacao) avaliarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaProposta(w, r)
	if !ok {
		return
	}
	var c struct {
		Nota          int16  `json:"nota"`
		Motivo        string `json:"motivo"`
		RespostaCerta string `json:"respostaCerta"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		recusarCorpo(w, err)
		return
	}
	c.Motivo, c.RespostaCerta = strings.TrimSpace(c.Motivo), strings.TrimSpace(c.RespostaCerta)
	if c.Nota != 1 && c.Nota != -1 {
		sessao.Problema(w, http.StatusBadRequest, "nota deve ser 1 ou -1")
		return
	}
	if utf8.RuneCountInString(c.Motivo) > motivoMaxAvaliacao {
		sessao.Problema(w, http.StatusBadRequest, "motivo deve ter até 300 caracteres")
		return
	}
	if utf8.RuneCountInString(c.RespostaCerta) > respostaCertaMax {
		sessao.Problema(w, http.StatusBadRequest, "resposta certa deve ter até 2000 caracteres")
		return
	}
	if c.Nota > 0 {
		c.Motivo, c.RespostaCerta = "", ""
	}
	quem, _ := sessao.Ler(r.Context())
	av, err := a.AvaliarResposta(r.Context(), quem, id, c.Nota, c.Motivo, c.RespostaCerta)
	responderInterna(w, r, av, err)
}
