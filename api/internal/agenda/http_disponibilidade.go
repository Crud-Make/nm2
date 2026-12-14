package agenda

import (
	"net/http"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type disponibilidadeJSON struct {
	Faixas []FaixaDoDia `json:"faixas"`
}

// verDisponibilidade é o GET /v1/agenda/disponibilidade/{id} (id do usuário).
func (m *Modulo) verDisponibilidade(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	f, err := m.VerDisponibilidade(r.Context(), quem, id)
	if err != nil {
		falhar(w, r, "ver disponibilidade", err)
		return
	}
	responder(w, http.StatusOK, disponibilidadeJSON{Faixas: f})
}

// salvarDisponibilidade é o PUT /v1/agenda/disponibilidade/{id}: troca todas as faixas; vazio volta ao escritório.
func (m *Modulo) salvarDisponibilidade(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var in disponibilidadeJSON
	if !lerCorpo(w, r, &in) {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	f, err := m.SalvarDisponibilidade(r.Context(), quem, id, in.Faixas)
	if err != nil {
		falhar(w, r, "salvar disponibilidade", err)
		return
	}
	responder(w, http.StatusOK, disponibilidadeJSON{Faixas: f})
}
