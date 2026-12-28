package tarefa

import (
	"net/http"
	"net/url"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// BloqueioImportacao é o schema BloqueioImportacao do contrato: o que ficou de fora, sem o nome do item.
type BloqueioImportacao struct {
	Tipo      string `json:"tipo"`
	IDExterno string `json:"idExterno"`
	Motivo    string `json:"motivo"`
	Espaco    string `json:"espaco"`
	Tarefas   int32  `json:"tarefas"`
	URL       string `json:"url"`
}

// bloqueiosHTTP lista até 500 itens que a rodada deixou de fora; total conta todos (spec 102, cenário 9).
func (im Importacoes) bloqueiosHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := importacaoDoCaminho(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	_, err := buscarImportacao(r.Context(), im.Banco, quem.TenantID, id)
	var linhas []db.ListarBloqueiosRow
	if err == nil {
		linhas, err = db.New(im.Banco).ListarBloqueios(r.Context(), db.ListarBloqueiosParams{TenantID: quem.TenantID, ImportacaoID: id})
	}
	if err != nil {
		falharImportacao(w, r, "bloqueios da importação", err)
		return
	}
	total, itens := int64(0), make([]BloqueioImportacao, 0, len(linhas))
	for _, l := range linhas {
		total = l.Total
		itens = append(itens, BloqueioImportacao{Tipo: l.Tipo, IDExterno: l.IDExterno, Motivo: l.Motivo, Espaco: l.Espaco,
			Tarefas: l.Tarefas, URL: urlNoClickUp(l.WorkspaceID, l.Tipo, l.IDExterno, l.EspacoExterno)})
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens, "total": total})
}

// urlNoClickUp abre o item no ClickUp, que confere o acesso de quem clica; o anexo não tem página e abre o espaço.
func urlNoClickUp(workspace, tipo, id, espaco string) string {
	const base = "https://app.clickup.com/"
	ws, id := base+url.PathEscape(workspace), url.PathEscape(id)
	switch tipo {
	case tipoMapaTarefa:
		return base + "t/" + id
	case tipoMapaLista:
		return ws + "/v/l/li/" + id
	case tipoMapaPasta:
		return ws + "/v/f/" + id
	case tipoMapaEspaco:
		return ws + "/v/s/" + id
	case tipoMapaDoc:
		return ws + "/v/dc/" + id
	}
	return ws + "/v/s/" + url.PathEscape(espaco)
}
