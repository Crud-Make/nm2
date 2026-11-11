package producao

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// EditarModelo troca o modelo inteiro; qualquer um da equipe edita (spec 034, cenário 3).
func EditarModelo(ctx context.Context, b Banco, nomes Nomes, tenantID, usuarioID, id pgtype.UUID, n NovoModelo) (Modelo, error) {
	m, err := db.New(b).EditarModelo(ctx, db.EditarModeloParams{
		TenantID: tenantID, ID: id, Tipo: n.Tipo, Area: textoOuNulo(n.Area), Categoria: n.Categoria, Nome: n.Nome,
		Descricao: textoOuNulo(n.Descricao), PalavrasChave: textoOuNulo(n.PalavrasChave), Conteudo: n.Conteudo,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Modelo{}, ErrNaoEncontrado
	}
	if err != nil {
		return Modelo{}, fmt.Errorf("editar modelo: %w", err)
	}
	return modeloComAutor(ctx, b, nomes, usuarioID, m)
}

func editarModeloHTTP(b Banco, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r)
		if !ok {
			return
		}
		n, ok := corpoDoModelo(w, r)
		if !ok {
			return
		}
		quem := identidade(r)
		m, err := EditarModelo(r.Context(), b, nomes, quem.TenantID, quem.UsuarioID, id, n)
		switch {
		case errors.Is(err, ErrNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Modelo não encontrado")
		case err != nil:
			falhar(w, r, "editar modelo", err)
		default:
			responder(w, http.StatusOK, m)
		}
	}
}
