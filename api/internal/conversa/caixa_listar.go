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
	f, err := filtroDaURL(r.URL.Query())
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

// filtroDaURL valida a query; canal, aba, naoLidas ou limite fora do contrato dão 400.
func filtroDaURL(q url.Values) (Filtro, error) {
	f := Filtro{Aba: q.Get("aba"), Canal: q.Get("canal"), Cursor: Cursor(q.Get("cursor")), Busca: q.Get("busca")}
	if f.Aba == "todas" {
		f.Aba = ""
	}
	if v := q.Get("naoLidas"); v != "" {
		so, err := strconv.ParseBool(v)
		if err != nil {
			return Filtro{}, ErrFiltroInvalido
		}
		f.SoNaoLidas = so
	}
	limite, err := limiteDaURL(q.Get("limite"))
	f.Limite = limite
	return f, err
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
