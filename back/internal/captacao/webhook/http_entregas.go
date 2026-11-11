package webhook

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

type entregaJSON struct {
	ID               string     `json:"id"`
	IDEntrega        string     `json:"idEntrega"`
	Evento           string     `json:"evento"`
	CriadaEm         time.Time  `json:"criadaEm"`
	EntregueEm       *time.Time `json:"entregueEm,omitempty"`
	Status           string     `json:"status"`
	Tentativas       int        `json:"tentativas"`
	UltimoStatusHTTP *int       `json:"ultimoStatusHttp,omitempty"`
	UltimoErro       string     `json:"ultimoErro,omitempty"`
}

func entregaParaJSON(e Entrega) entregaJSON {
	j := entregaJSON{
		ID: e.ID.String(), IDEntrega: e.IDEntrega.String(), Evento: e.Evento, CriadaEm: e.CriadaEm,
		Status: e.Status, Tentativas: e.Tentativas, UltimoErro: e.UltimoErro,
	}
	if !e.EntregueEm.IsZero() {
		j.EntregueEm = &e.EntregueEm
	}
	if e.UltimoStatusHTTP != 0 {
		j.UltimoStatusHTTP = &e.UltimoStatusHTTP
	}
	return j
}

func (m *Modulo) entregasHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var cursor pgtype.UUID
	if c := r.URL.Query().Get("cursor"); c != "" && cursor.Scan(c) != nil {
		sessao.Problema(w, http.StatusBadRequest, "cursor invalido")
		return
	}
	itens, proximo, err := m.ListarEntregas(r.Context(), tenant, id, cursor)
	if err != nil {
		falhar(w, r, "entregas", err)
		return
	}
	saida := make([]entregaJSON, len(itens))
	for i, e := range itens {
		saida[i] = entregaParaJSON(e)
	}
	corpo := map[string]any{"itens": saida}
	if proximo.Valid {
		corpo["proximoCursor"] = proximo.String()
	}
	responder(w, http.StatusOK, corpo)
}

func (m *Modulo) reenviarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	e, err := m.Reenviar(r.Context(), tenant, id)
	if err != nil {
		falhar(w, r, "reenviar", err)
		return
	}
	responder(w, http.StatusAccepted, entregaParaJSON(e))
}
