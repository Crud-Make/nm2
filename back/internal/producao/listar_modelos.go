package producao

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// ListarModelos devolve os modelos da aba, favoritos de quem pede primeiro e depois por nome (spec 034, cenários 1 e 2).
func ListarModelos(ctx context.Context, b Banco, tenantID, usuarioID pgtype.UUID, tipo, busca string) ([]Modelo, error) {
	linhas, err := db.New(b).ListarModelos(ctx, db.ListarModelosParams{
		TenantID: tenantID, UsuarioID: usuarioID, Tipo: tipo, Busca: textoOuNulo(busca),
	})
	if err != nil {
		return nil, fmt.Errorf("listar modelos: %w", err)
	}
	modelos := make([]Modelo, len(linhas))
	for i, l := range linhas {
		modelos[i] = Modelo{
			ID: l.ID.String(), Tipo: l.Tipo, Area: l.Area.String, Categoria: l.Categoria, Nome: l.Nome,
			Descricao: l.Descricao.String, PalavrasChave: l.PalavrasChave.String, Conteudo: l.Conteudo,
			Favorito: l.Favorito, CriadoEm: l.CriadoEm.Time, AtualizadoEm: l.AtualizadoEm.Time,
		}
		if l.AutorID.Valid {
			modelos[i].Autor = &Pessoa{ID: l.AutorID.String(), Nome: l.AutorNome.String}
		}
	}
	return modelos, nil
}

func listarModelosHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tipo, busca := r.URL.Query().Get("tipo"), strings.TrimSpace(r.URL.Query().Get("busca"))
		if !tipos[tipo] || utf8.RuneCountInString(busca) > 100 {
			sessao.Problema(w, http.StatusBadRequest, "Filtros inválidos")
			return
		}
		quem := identidade(r)
		modelos, err := ListarModelos(r.Context(), b, quem.TenantID, quem.UsuarioID, tipo, busca)
		if err != nil {
			falhar(w, r, "listar modelos", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": modelos})
	}
}
