package conversa

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type paginaConversasJSON struct {
	Itens         []conversaJSON `json:"itens"`
	ProximoCursor Cursor         `json:"proximoCursor,omitempty"`
}

// listar é o GET /v1/conversas: conversas, contatos e nomes de quem assumiu, sem uma consulta por linha.
func (m *Modulo) listar(w http.ResponseWriter, r *http.Request) {
	f, err := filtroDaURL(r)
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "filtro invalido")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	p, err := ListarConversas(r.Context(), m.pool, tenant, f)
	if errors.Is(err, ErrFiltroInvalido) || errors.Is(err, ErrCursorInvalido) {
		sessao.Problema(w, http.StatusBadRequest, "filtro invalido")
		return
	}
	if err != nil {
		falhar(w, r, "listar conversas", err)
		return
	}
	nomes, err := m.nomesDe(r.Context(), tenant, quemAssumiu(p.Conversas)...)
	if err != nil {
		falhar(w, r, "nomes de quem assumiu", err)
		return
	}
	corpo := paginaConversasJSON{Itens: make([]conversaJSON, 0, len(p.Conversas)), ProximoCursor: p.Proximo}
	for _, c := range p.Conversas {
		corpo.Itens = append(corpo.Itens, c.paraJSON(nomes))
	}
	responder(w, http.StatusOK, corpo)
}

// filtroDaURL valida a query; aba, canal, tipo, naoLidas, parada, comConsulta, numero, agente, modoEtiquetas ou limite fora do contrato
// dão 400. Quem está logado vem da sessão: é o dono da aba Minhas.
func filtroDaURL(r *http.Request) (Filtro, error) {
	q := r.URL.Query()
	f := Filtro{Aba: q.Get("aba"), Canal: q.Get("canal"), Cursor: Cursor(q.Get("cursor")), Busca: q.Get("busca"),
		Etiquetas: q["etiquetas"], Tipo: q.Get("tipo")}
	if id, ok := sessao.Ler(r.Context()); ok {
		f.UsuarioID = id.UsuarioID
	}
	var err error
	if f.SoNaoLidas, err = boolDaURL(q.Get("naoLidas")); err != nil {
		return Filtro{}, err
	}
	if f.Parada, err = boolDaURL(q.Get("parada")); err != nil {
		return Filtro{}, err
	}
	if f.ComConsulta, err = boolDaURL(q.Get("comConsulta")); err != nil {
		return Filtro{}, err
	}
	if f.SoFavoritas, err = boolDaURL(q.Get("favoritas")); err != nil {
		return Filtro{}, err
	}
	if f.Arquivadas, err = boolDaURL(q.Get("arquivadas")); err != nil {
		return Filtro{}, err
	}
	if f.SoEsperando, err = boolDaURL(q.Get("esperando")); err != nil {
		return Filtro{}, err
	}
	if err := numeroEModoDaURL(q, &f); err != nil {
		return Filtro{}, err
	}
	f.Limite, err = limiteDaURL(q.Get("limite"))
	return f, err
}

// boolDaURL aceita vazio (falso) ou um booleano do strconv.
func boolDaURL(v string) (bool, error) {
	if v == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, ErrFiltroInvalido
	}
	return b, nil
}

// numeroEModoDaURL lê o número WhatsApp e o agente criado (uuids) e o modo das etiquetas (e, o padrão, ou ou).
func numeroEModoDaURL(q url.Values, f *Filtro) error {
	if v := q.Get("numero"); v != "" {
		if err := f.Numero.Scan(v); err != nil {
			return ErrFiltroInvalido
		}
	}
	if v := q.Get("agente"); v != "" {
		if err := f.Agente.Scan(v); err != nil {
			return ErrFiltroInvalido
		}
	}
	switch q.Get("modoEtiquetas") {
	case "", "e":
	case "ou":
		f.ModoOu = true
	default:
		return ErrFiltroInvalido
	}
	return nil
}

// limiteDaURL aceita vazio (padrão do caso de uso) ou inteiro de 1 a 100.
func limiteDaURL(v string) (int, error) {
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 100 {
		return 0, ErrFiltroInvalido
	}
	return n, nil
}

func quemAssumiu(cs []Resumo) []pgtype.UUID {
	ids := make([]pgtype.UUID, 0, len(cs))
	for _, c := range cs {
		ids = append(ids, c.AssumidaPor)
	}
	return ids
}
