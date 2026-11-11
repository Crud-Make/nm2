package captacao

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

func (m *Modulo) listarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	fontes, err := m.ListarFontes(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "listar", err)
		return
	}
	itens := make([]fonteJSON, len(fontes))
	for i, f := range fontes {
		itens[i] = m.paraJSON(f)
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (m *Modulo) criarHTTP(w http.ResponseWriter, r *http.Request) {
	c, ok := lerFonte(w, r, true)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	f, err := m.CriarFonte(r.Context(), tenant, c.dados())
	if err != nil {
		falhar(w, r, "criar", err)
		return
	}
	responder(w, http.StatusCreated, m.paraJSON(f))
}

func (m *Modulo) alterarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	c, ok := lerFonte(w, r, false)
	if !ok {
		return
	}
	f, err := m.AlterarFonte(r.Context(), tenant, id, c.dados())
	if err != nil {
		falhar(w, r, "alterar", err)
		return
	}
	responder(w, http.StatusOK, m.paraJSON(f))
}

func (m *Modulo) gerarSegredoHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	segredo, err := m.GerarSegredo(r.Context(), tenant, id)
	if err != nil {
		falhar(w, r, "gerar segredo", err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	responder(w, http.StatusOK, map[string]string{"segredo": segredo})
}

func (m *Modulo) removerSegredoHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	if err := m.RemoverSegredo(r.Context(), tenant, id); err != nil {
		falhar(w, r, "remover segredo", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type chegadaJSON struct {
	ID         string      `json:"id"`
	RecebidaEm string      `json:"recebidaEm"`
	Resultado  string      `json:"resultado"`
	Motivo     string      `json:"motivo,omitempty"`
	Contato    *contatoRef `json:"contato,omitempty"`
}

type contatoRef struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

func (m *Modulo) chegadasHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var cursor pgtype.UUID
	if c := r.URL.Query().Get("cursor"); c != "" && cursor.Scan(c) != nil {
		sessao.Problema(w, http.StatusBadRequest, "cursor invalido")
		return
	}
	itens, proximo, err := m.ListarChegadas(r.Context(), tenant, id, cursor)
	if err != nil {
		falhar(w, r, "chegadas", err)
		return
	}
	saida := make([]chegadaJSON, len(itens))
	for i, c := range itens {
		saida[i] = chegadaJSON{ID: c.ID.String(), RecebidaEm: c.RecebidaEm.Format("2006-01-02T15:04:05Z07:00"), Resultado: c.Resultado, Motivo: c.Motivo}
		if c.ContatoID.Valid {
			saida[i].Contato = &contatoRef{ID: c.ContatoID.String(), Nome: c.ContatoNome}
		}
	}
	corpo := map[string]any{"itens": saida}
	if proximo.Valid {
		corpo["proximoCursor"] = proximo.String()
	}
	responder(w, http.StatusOK, corpo)
}
