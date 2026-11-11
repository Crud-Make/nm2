package conversa

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

type paginaMensagensJSON struct {
	Itens         []mensagemJSON `json:"itens"`
	ProximoCursor Cursor         `json:"proximoCursor,omitempty"`
}

// ver é o GET /v1/conversas/{id}: o cabeçalho da conversa aberta.
func (m *Modulo) ver(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	c, err := VerConversa(r.Context(), m.pool, tenant, id)
	m.responderConversa(w, r, c, err)
}

// mensagens é o GET /v1/conversas/{id}/mensagens: da mais recente para trás, com o nome de quem enviou.
func (m *Modulo) mensagens(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	limite, err := limiteDaURL(r.URL.Query().Get("limite"))
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "filtro invalido")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	p, err := ListarMensagens(r.Context(), m.pool, tenant, id, Cursor(r.URL.Query().Get("antes")), limite)
	switch {
	case errors.Is(err, ErrCursorInvalido):
		sessao.Problema(w, http.StatusBadRequest, "cursor invalido")
		return
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		return
	case err != nil:
		falhar(w, r, "listar mensagens", err)
		return
	}
	nomes, err := m.nomesDe(r.Context(), tenant, quemEnviou(p.Mensagens)...)
	if err != nil {
		falhar(w, r, "nomes de quem enviou", err)
		return
	}
	midias, err := m.midias.DasMensagens(r.Context(), tenant, idsDe(p.Mensagens))
	if err != nil {
		falhar(w, r, "mídias das mensagens", err)
		return
	}
	corpo := paginaMensagensJSON{Itens: make([]mensagemJSON, 0, len(p.Mensagens)), ProximoCursor: p.Anterior}
	for _, msg := range p.Mensagens {
		corpo.Itens = append(corpo.Itens, msg.paraJSON(nomes, midias))
	}
	responder(w, http.StatusOK, corpo)
}

func idsDe(ms []Item) []pgtype.UUID {
	ids := make([]pgtype.UUID, 0, len(ms))
	for _, msg := range ms {
		ids = append(ids, msg.ID)
	}
	return ids
}

func quemEnviou(ms []Item) []pgtype.UUID {
	ids := make([]pgtype.UUID, 0, len(ms))
	for _, msg := range ms {
		ids = append(ids, msg.EnviadaPor)
	}
	return ids
}

// responderConversa fecha ver, assumir e devolver: 404 para conversa fora do tenant, senão o resumo com o nome de quem assumiu.
func (m *Modulo) responderConversa(w http.ResponseWriter, r *http.Request, c Resumo, err error) {
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		return
	}
	if err != nil {
		falhar(w, r, "conversa", err)
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	nomes, err := m.nomesDe(r.Context(), tenant, c.AssumidaPor)
	if err != nil {
		falhar(w, r, "nome de quem assumiu", err)
		return
	}
	responder(w, http.StatusOK, c.paraJSON(nomes))
}
