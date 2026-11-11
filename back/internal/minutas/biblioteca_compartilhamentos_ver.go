package minutas

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// verCompartilhamentosPasta é o GET /v1/biblioteca/pastas/{id}/compartilhamentos; só o dono.
func (a *Arquivos) verCompartilhamentosPasta(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	if _, ok := a.permissaoPasta(w, r, id, soDono); ok {
		a.listarCompartilhamentos(w, r, id, pgtype.UUID{})
	}
}

// verCompartilhamentosItem é o GET /v1/biblioteca/itens/{id}/compartilhamentos; só o dono.
func (a *Arquivos) verCompartilhamentosItem(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	if _, ok := a.permissaoItem(w, r, id, soDono); ok {
		a.listarCompartilhamentos(w, r, pgtype.UUID{}, id)
	}
}

// listarCompartilhamentos devolve a lista de hoje para a tela partir dela ao gravar (o PUT troca a lista inteira).
func (a *Arquivos) listarCompartilhamentos(w http.ResponseWriter, r *http.Request, pasta, item pgtype.UUID) {
	tenant, _ := sessao.TenantID(r.Context())
	linhas, err := db.New(a.pool).ListarCompartilhamentos(r.Context(), db.ListarCompartilhamentosParams{
		TenantID: tenant, PastaID: pasta, ItemID: item,
	})
	if err != nil {
		erroInternoArquivo(w, r, "listar compartilhamentos", err)
		return
	}
	lista := make([]compartilhamentoJSON, 0, len(linhas))
	for _, l := range linhas {
		c := compartilhamentoJSON{Com: "equipe", UsuarioID: l.UsuarioID, Permissao: l.Permissao}
		if l.UsuarioID.Valid {
			c.Com = "usuario"
		}
		lista = append(lista, c)
	}
	escreverJSONArquivos(w, http.StatusOK, map[string]any{"compartilhamentos": lista})
}
