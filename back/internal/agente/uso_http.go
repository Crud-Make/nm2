package agente

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// usoJSON é o UsoDoMes do contrato: sem valor em dinheiro (spec 023).
type usoJSON struct {
	Mes        string  `json:"mes"`
	Percentual float64 `json:"percentual"`
	Bloqueado  bool    `json:"bloqueado"`
}

func (m *Modulo) usoDoMesHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	u, err := m.consumo.ler(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "uso do mês", err)
		return
	}
	responder(w, http.StatusOK, usoJSON{Mes: u.mes.Format(time.DateOnly), Percentual: u.percentual(), Bloqueado: u.bloqueado()})
}
