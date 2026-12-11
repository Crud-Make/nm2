package funil

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func idDoCaminho(r *http.Request, nome string) (pgtype.UUID, bool) {
	var id pgtype.UUID
	return id, id.Scan(r.PathValue(nome)) == nil
}

func listarPlaybooksHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		ps, err := ListarPlaybooks(r.Context(), b, tenant)
		if err != nil {
			falhar(w, r, "playbooks", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": ps})
	}
}

func salvarPlaybookHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxPlaybook {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, corpoMaxPlaybook)
		etapa, ok := idDoCaminho(r, "etapaId")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, "Etapa não encontrada")
			return
		}
		var d DadosPlaybook
		if err := lerCorpo(r, &d); err != nil {
			recusarCorpo(w, err)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		p, err := SalvarPlaybook(r.Context(), b, tenant, etapa, d)
		responderEtapa(w, r, http.StatusOK, p, err)
	}
}

func apagarPlaybookHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		etapa, ok := idDoCaminho(r, "etapaId")
		tenant, _ := sessao.TenantID(r.Context())
		q := db.New(b)
		// etapa de outro escritório ou inexistente é 404, como no salvar
		_, err := q.EtapaParaApagar(r.Context(), db.EtapaParaApagarParams{TenantID: tenant, ID: etapa})
		if !ok || errors.Is(err, pgx.ErrNoRows) {
			sessao.Problema(w, http.StatusNotFound, "Etapa não encontrada")
			return
		}
		if err == nil {
			err = q.ApagarPlaybook(r.Context(), db.ApagarPlaybookParams{TenantID: tenant, EtapaID: etapa})
		}
		if err != nil {
			falhar(w, r, "apagar playbook", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func playbookDoContatoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		contato, ok := idDoCaminho(r, "id")
		tenant, _ := sessao.TenantID(r.Context())
		p, err := PlaybookDoContato(r.Context(), b, tenant, contato)
		if !ok || errors.Is(err, ErrSemPlaybook) {
			sessao.Problema(w, http.StatusNotFound, "Contato sem playbook")
			return
		}
		if err != nil {
			falhar(w, r, "playbook do contato", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
