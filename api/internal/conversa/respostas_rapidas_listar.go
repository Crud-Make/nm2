package conversa

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ListarRespostasRapidas devolve as pessoais de usuarioID e as compartilhadas, a mais recentemente alterada primeiro
// (spec 059, regra 1). usuarioID nulo é o agente: só as compartilhadas. busca filtra título ou atalho por trecho.
func ListarRespostasRapidas(ctx context.Context, b Banco, tenantID, usuarioID pgtype.UUID, busca string) ([]RespostaRapida, error) {
	linhas, err := db.New(b).ListarRespostasRapidas(ctx, db.ListarRespostasRapidasParams{
		TenantID: tenantID, UsuarioID: usuarioID, Busca: strings.TrimSpace(busca),
	})
	if err != nil {
		return nil, fmt.Errorf("listar respostas rápidas: %w", err)
	}
	itens := make([]RespostaRapida, len(linhas))
	for i, l := range linhas {
		itens[i] = paraResposta(l)
	}
	return itens, nil
}

// listarRespostasHTTP é o GET /v1/respostas-rapidas.
func listarRespostasHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		busca := r.URL.Query().Get("busca")
		if utf8.RuneCountInString(busca) > buscaRespostaMax {
			sessao.Problema(w, http.StatusBadRequest, "busca acima de 80 caracteres")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		lista, err := ListarRespostasRapidas(r.Context(), b, quem.TenantID, quem.UsuarioID, busca)
		if err != nil {
			falhar(w, r, "listar respostas rapidas", err)
			return
		}
		itens := make([]RespostaRapidaJSON, len(lista))
		for i, rr := range lista {
			itens[i] = rr.JSON()
		}
		responder(w, http.StatusOK, map[string][]RespostaRapidaJSON{"itens": itens})
	}
}
