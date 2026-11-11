package producao

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// CriarModelo grava o modelo com quem está logado como autor (spec 034, cenário 3).
func CriarModelo(ctx context.Context, b Banco, nomes Nomes, tenantID, autorID pgtype.UUID, n NovoModelo) (Modelo, error) {
	m, err := db.New(b).CriarModelo(ctx, db.CriarModeloParams{
		TenantID: tenantID, Tipo: n.Tipo, Area: textoOuNulo(n.Area), Categoria: n.Categoria, Nome: n.Nome,
		Descricao: textoOuNulo(n.Descricao), PalavrasChave: textoOuNulo(n.PalavrasChave), Conteudo: n.Conteudo,
		AutorID: autorID,
	})
	if err != nil {
		return Modelo{}, fmt.Errorf("criar modelo: %w", err)
	}
	return modeloComAutor(ctx, b, nomes, autorID, m)
}

// corpoDoModelo lê e confere o corpo de criar e editar; false = já respondeu o erro.
func corpoDoModelo(w http.ResponseWriter, r *http.Request) (NovoModelo, bool) {
	var c corpoModelo
	if err := lerCorpo(r, &c); err != nil {
		recusarCorpo(w, err)
		return NovoModelo{}, false
	}
	if !c.formatoValido() {
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
		return NovoModelo{}, false
	}
	n, titulo := c.novo()
	if titulo != "" {
		sessao.Problema(w, http.StatusUnprocessableEntity, titulo)
		return NovoModelo{}, false
	}
	return n, true
}

func criarModeloHTTP(b Banco, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, ok := corpoDoModelo(w, r)
		if !ok {
			return
		}
		quem := identidade(r)
		m, err := CriarModelo(r.Context(), b, nomes, quem.TenantID, quem.UsuarioID, n)
		if err != nil {
			falhar(w, r, "criar modelo", err)
			return
		}
		responder(w, http.StatusCreated, m)
	}
}
