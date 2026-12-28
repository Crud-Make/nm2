package historico

import (
	"net/http"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// listarEventosHTTP lista a trilha das mudanças de permissão; a auditoria leva o filtro e os IDs listados (o retrato
// só tem estados, ids e áreas).
func (m *Modulo) listarEventosHTTP(w http.ResponseWriter, r *http.Request) {
	foto, tamanho, ok := permPagina(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	q := r.URL.Query()
	if q.Has("idExterno") && q.Get("idExterno") == "" {
		sessao.Problema(w, http.StatusBadRequest, "idExterno vazio")
		return
	}
	p, err := m.ListarEventos(r.Context(), quem, foto, q.Get("idExterno"), q.Get("cursor"), tamanho)
	ids := make([]string, 0, len(p.Itens))
	for _, it := range p.Itens {
		ids = append(ids, it.IDExterno)
	}
	m.permAuditar(r, quem, Auditoria{Ferramenta: "listar_eventos_permissoes_historicas", FotografiaID: foto,
		Itens: len(p.Itens), Fontes: ids, Parametros: permParametros(map[string]any{"idExterno": q.Get("idExterno"),
			"tamanho": tamanho})}, err)
	permResponder(w, r, "listar eventos de permissão do histórico", p, err)
}
