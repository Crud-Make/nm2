package webhook

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

type destinoJSON struct {
	ID              string     `json:"id"`
	Nome            string     `json:"nome"`
	URL             string     `json:"url"`
	Eventos         []string   `json:"eventos"`
	Ativo           bool       `json:"ativo"`
	PausadoMotivo   string     `json:"pausadoMotivo,omitempty"`
	UltimaEntregaEm *time.Time `json:"ultimaEntregaEm,omitempty"`
	Segredo         string     `json:"segredo,omitempty"`
}

func paraJSON(d Destino) destinoJSON {
	j := destinoJSON{ID: d.ID.String(), Nome: d.Nome, URL: d.URL, Eventos: d.Eventos, Ativo: d.Ativo, PausadoMotivo: d.PausadoMotivo}
	if !d.UltimaEntregaEm.IsZero() {
		j.UltimaEntregaEm = &d.UltimaEntregaEm
	}
	return j
}

type corpoDestino struct {
	Nome    *string  `json:"nome"`
	URL     *string  `json:"url"`
	Eventos []string `json:"eventos"`
	Ativo   *bool    `json:"ativo"`
}

// valido confere os limites do contrato; criar exige nome, url e eventos.
func (c corpoDestino) valido(criar bool) bool {
	if criar && (c.Nome == nil || c.URL == nil || c.Eventos == nil) {
		return false
	}
	if c.Nome != nil && (utf8.RuneCountInString(*c.Nome) < 1 || utf8.RuneCountInString(*c.Nome) > 80) {
		return false
	}
	if c.URL != nil && (len(*c.URL) < 8 || len(*c.URL) > 2000) {
		return false
	}
	return c.Eventos == nil || eventosValidos(c.Eventos)
}

func ler(w http.ResponseWriter, r *http.Request, criar bool) (Dados, bool) {
	var c corpoDestino
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMax)).Decode(&c)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return Dados{}, false
	}
	if err != nil || !c.valido(criar) {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return Dados{}, false
	}
	return Dados(c), true
}

func (m *Modulo) listarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	destinos, err := m.ListarDestinos(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "listar", err)
		return
	}
	itens := make([]destinoJSON, len(destinos))
	for i, d := range destinos {
		itens[i] = paraJSON(d)
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (m *Modulo) criarHTTP(w http.ResponseWriter, r *http.Request) {
	d, ok := ler(w, r, true)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	destino, segredo, err := m.CriarDestino(r.Context(), tenant, d)
	if err != nil {
		falhar(w, r, "criar", err)
		return
	}
	j := paraJSON(destino)
	j.Segredo = segredo
	w.Header().Set("Cache-Control", "no-store")
	responder(w, http.StatusCreated, j)
}

func (m *Modulo) alterarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	if err := m.conferirDono(r.Context(), tenant, id); err != nil {
		falhar(w, r, "alterar", err)
		return
	}
	d, ok := ler(w, r, false)
	if !ok {
		return
	}
	destino, err := m.AlterarDestino(r.Context(), tenant, id, d)
	if err != nil {
		falhar(w, r, "alterar", err)
		return
	}
	responder(w, http.StatusOK, paraJSON(destino))
}

func (m *Modulo) apagarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	if err := m.ApagarDestino(r.Context(), tenant, id); err != nil {
		falhar(w, r, "apagar", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m *Modulo) trocarSegredoHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	segredo, err := m.TrocarSegredo(r.Context(), tenant, id)
	if err != nil {
		falhar(w, r, "trocar segredo", err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	responder(w, http.StatusOK, map[string]string{"segredo": segredo})
}

func (m *Modulo) testarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	t, err := m.Testar(r.Context(), tenant, id)
	if err != nil {
		falhar(w, r, "testar", err)
		return
	}
	responder(w, http.StatusOK, t)
}
