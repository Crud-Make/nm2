package controladoria

import (
	"encoding/json"
	"net/http"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ItemHistorico é uma escrita na pasta (spec 077, item 6).
type ItemHistorico struct {
	ID        string          `json:"id"`
	Acao      string          `json:"acao"`
	AutorID   string          `json:"autorId,omitempty"`
	AutorNome string          `json:"autorNome"`
	Antes     json.RawMessage `json:"antes,omitempty"`
	Depois    json.RawMessage `json:"depois,omitempty"`
	CriadoEm  string          `json:"criadoEm"`
}

func historicoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := pastaDoTenant(r.Context(), b, quem.TenantID, cliente); err != nil {
			falharAnexo(w, r, err)
			return
		}
		linhas, err := db.New(b).ListarHistorico(r.Context(), db.ListarHistoricoParams{TenantID: quem.TenantID, ClienteID: cliente})
		if err != nil {
			falhar(w, r, "historico", err)
			return
		}
		itens := make([]ItemHistorico, 0, len(linhas))
		for _, l := range linhas {
			h := ItemHistorico{ID: l.ID.String(), Acao: l.Acao, AutorNome: l.AutorNome, Antes: l.Antes, Depois: l.Depois, CriadoEm: l.CriadoEm.Time.Format(timeJSON)}
			if l.AutorID.Valid {
				h.AutorID = l.AutorID.String()
			}
			itens = append(itens, h)
		}
		responder(w, http.StatusOK, map[string]any{"itens": itens})
	}
}
