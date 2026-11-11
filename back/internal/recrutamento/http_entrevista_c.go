package recrutamento

import (
	"errors"
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Corpos máximos do x-limites da parte c.
const (
	corpoAgendar = 2048
	corpoConvite = 512
)

func (s *Servico) agendarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	var n NovaEntrevista
	if !lerJSON(w, r, &n) {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	e, err := s.Agendar(r.Context(), quem, id, n)
	if errors.Is(err, ErrConflito) {
		sessao.Problema(w, http.StatusConflict, "candidato nao esta registrado")
		return
	}
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusCreated, e)
}

func (s *Servico) convidarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	var corpo struct {
		Template string `json:"template"`
	}
	if !lerJSON(w, r, &corpo) {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	c, err := s.Convidar(r.Context(), tenant, id, corpo.Template)
	if errors.Is(err, ErrSemTemplate) {
		sessao.Problema(w, http.StatusConflict, OrientacaoTemplate)
		return
	}
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusAccepted, c)
}
