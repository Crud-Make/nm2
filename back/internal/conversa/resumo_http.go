package conversa

import (
	"errors"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

type resumoJSON struct {
	Resumo       string     `json:"resumo"`
	Compromissos []string   `json:"compromissos"`
	ResumoEm     *time.Time `json:"resumoEm,omitempty"`
}

// verResumo é o GET /v1/conversas/{id}/resumo: o que o Operador gravou, vazio antes do primeiro turno.
func (m *Modulo) verResumo(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	res, err := VerResumo(r.Context(), m.pool, tenant, id)
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		return
	}
	if err != nil {
		falhar(w, r, "ver resumo", err)
		return
	}
	j := resumoJSON{Resumo: res.Resumo, Compromissos: res.Compromissos}
	if !res.Em.IsZero() {
		j.ResumoEm = &res.Em
	}
	responder(w, http.StatusOK, j)
}
