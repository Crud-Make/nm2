package controladoria

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Novidade é uma escrita do Caco numa pasta, com o resumo pronto para a tela.
type Novidade struct {
	ID          string `json:"id"`
	ClienteID   string `json:"clienteId"`
	ClienteNome string `json:"clienteNome"`
	Resumo      string `json:"resumo"`
	CriadaEm    string `json:"criadaEm"`
}

var resumoDaAcao = map[string]string{
	"pasta_criada":         "Caco criou a pasta",
	"documento_guardado":   "Caco guardou um documento",
	"documento_movido":     "Caco ligou um documento ao processo",
	"pendencia_registrada": "Caco registrou pendência",
	"pendencia_resolvida":  "Caco resolveu uma pendência",
	"tarefa_importada":     "Caco importou uma tarefa",
}

// RotasNovidades entrega GET /v1/controladoria/novidades.
func RotasNovidades(v sessao.Validador, b Transacional) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), novidadesHTTP(b))
	return []rota.Rota{{Metodo: http.MethodGet, Caminho: "/v1/controladoria/novidades", Handler: h}}
}

func novidadesHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		p := db.ListarNovidadesCacoParams{TenantID: quem.TenantID}
		if s := r.URL.Query().Get("desde"); s != "" {
			t, err := time.Parse(time.RFC3339, s)
			if err != nil {
				responder(w, http.StatusBadRequest, map[string]string{"title": "desde inválido"})
				return
			}
			p.Desde = pgtype.Timestamptz{Time: t, Valid: true}
		}
		linhas, err := db.New(b).ListarNovidadesCaco(r.Context(), p)
		if err != nil {
			falhar(w, r, "novidades", err)
			return
		}
		itens := make([]Novidade, 0, len(linhas))
		for _, l := range linhas {
			resumo, ok := resumoDaAcao[l.Acao]
			if !ok {
				resumo = "Caco atualizou a pasta"
			}
			itens = append(itens, Novidade{ID: l.ID.String(), ClienteID: l.ClienteID.String(), ClienteNome: l.ClienteNome,
				Resumo: resumo, CriadaEm: l.CriadoEm.Time.Format(timeJSON)})
		}
		responder(w, http.StatusOK, map[string]any{"itens": itens})
	}
}
