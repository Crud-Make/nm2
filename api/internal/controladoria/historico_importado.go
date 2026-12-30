package controladoria

import (
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FonteImportada é uma fonte de conhecimento (Drive, ClickUp, importação) ligada à pasta; só leitura.
type FonteImportada struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Texto    string `json:"texto"`
	CriadaEm string `json:"criadaEm"`
}

const sqlHistoricoImportado = `SELECT id, nome, texto, criada_em FROM fontes_conhecimento f
WHERE tenant_id = $1 AND cliente_id = $2 AND estado <> 'arquivada' AND ` + sqlVisivel + ` AND ` + sqlSemTravado + ` ORDER BY nome LIMIT 500`

func historicoImportadoHTTP(b Transacional, travadas TarefasTravadas) http.HandlerFunc {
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
		fora, err := travadas(r.Context(), quem)
		var rows pgx.Rows
		if err == nil {
			rows, err = b.Query(r.Context(), sqlHistoricoImportado, quem.TenantID, cliente, quem.Papel == sessao.Admin, quem.Areas, fora)
		}
		if err != nil {
			falhar(w, r, "historico_importado", fmt.Errorf("listar importados: %w", err))
			return
		}
		defer rows.Close()
		itens := []FonteImportada{}
		for rows.Next() {
			var (
				id pgtype.UUID
				f  FonteImportada
				em pgtype.Timestamptz
			)
			if err := rows.Scan(&id, &f.Nome, &f.Texto, &em); err != nil {
				falhar(w, r, "historico_importado", fmt.Errorf("ler importado: %w", err))
				return
			}
			f.ID, f.CriadaEm = id.String(), em.Time.Format(timeJSON)
			itens = append(itens, f)
		}
		if err := rows.Err(); err != nil {
			falhar(w, r, "historico_importado", fmt.Errorf("listar importados: %w", err))
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": itens})
	}
}
