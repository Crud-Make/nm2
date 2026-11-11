package tarefa

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// ListarCampos é o gerenciador central: os campos fora da lixeira (ou só os da lixeira), por nome, com os usos.
func ListarCampos(ctx context.Context, b Banco, quem sessao.Identidade, apagados bool) ([]CampoPersonalizado, error) {
	linhas, err := db.New(b).ListarCampos(ctx, db.ListarCamposParams{TenantID: quem.TenantID, Apagados: apagados})
	if err != nil {
		return nil, fmt.Errorf("listar campos: %w", err)
	}
	saida := make([]CampoPersonalizado, 0, len(linhas))
	for _, l := range linhas {
		c, err := campoDe(db.Campo{
			ID: l.ID, Nome: l.Nome, Tipo: l.Tipo, Config: l.Config, Descricao: l.Descricao, Obrigatorio: l.Obrigatorio,
			EspacoID: l.EspacoID, PastaID: l.PastaID, ListaID: l.ListaID, ApagadoEm: l.ApagadoEm,
		})
		if err != nil {
			return nil, err
		}
		c.Usos = &UsosCampo{Listas: l.Listas, Valores: l.Valores}
		saida = append(saida, c)
	}
	return saida, nil
}

func listarCamposHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apagados := r.URL.Query().Get("apagados")
		if apagados != "" && apagados != "true" && apagados != "false" {
			sessao.Problema(w, http.StatusBadRequest, "apagados deve ser true ou false")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		cs, err := ListarCampos(r.Context(), b, quem, apagados == "true")
		if err != nil {
			falharClickNM(w, r, "listar campos", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": cs})
	}
}
