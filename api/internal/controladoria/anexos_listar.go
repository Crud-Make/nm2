package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ListarAnexos devolve os anexos da pasta ativa, do mais novo ao mais velho, com quem enviou num join.
// processo zero = todos (spec 077).
func ListarAnexos(ctx context.Context, b Banco, tenant, cliente, processo pgtype.UUID) ([]Anexo, error) {
	q := db.New(b)
	ativa, err := q.PastaAtiva(ctx, db.PastaAtivaParams{TenantID: tenant, ID: cliente})
	if err != nil {
		return nil, fmt.Errorf("conferir pasta: %w", err)
	}
	if !ativa {
		return nil, ErrClienteNaoEncontrado
	}
	linhas, err := q.ListarAnexos(ctx, db.ListarAnexosParams{TenantID: tenant, ClienteID: cliente, ProcessoID: processo})
	if err != nil {
		return nil, fmt.Errorf("listar anexos: %w", err)
	}
	anexos := make([]Anexo, 0, len(linhas))
	for _, l := range linhas {
		a := Anexo{ID: l.ID.String(), Nome: l.Nome, Origem: l.Origem, Versao: l.Versao, Mime: l.Mime,
			Tamanho: l.Tamanho, EnviadoPorNome: l.EnviadoPorNome, CriadoEm: l.CriadoEm.Time, Tipo: l.Tipo.String}
		if l.ProcessoID.Valid {
			a.ProcessoID = l.ProcessoID.String()
		}
		if l.EnviadoPor.Valid {
			s := l.EnviadoPor.String()
			a.EnviadoPor = &s
		}
		anexos = append(anexos, a)
	}
	return anexos, nil
}

func listarAnexosHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		var processo pgtype.UUID
		if p := r.URL.Query().Get("processoId"); p != "" && processo.Scan(p) != nil {
			sessao.Problema(w, http.StatusBadRequest, "processoId invalido")
			return
		}
		anexos, err := ListarAnexos(r.Context(), b, tenant, cliente, processo)
		switch {
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case err != nil:
			falhar(w, r, "listar anexos", err)
		default:
			responder(w, http.StatusOK, map[string]any{"itens": anexos})
		}
	}
}
