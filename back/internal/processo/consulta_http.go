package processo

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// RotasConsulta entrega o GET /v1/conversas/{id}/processos: o andamento ao cliente da conversa (spec 026, cenário 15).
func RotasConsulta(v sessao.Validador, pool *pgxpool.Pool) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(60, time.Minute), consultarHTTP(pool))
	return []rota.Rota{{Metodo: http.MethodGet, Caminho: "/v1/conversas/{id}/processos", Handler: h}}
}

// consultarHTTP: de outro escritório 404; sem CPF confirmado 403; segredo de justiça não aparece.
func consultarHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDaRota(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		c, err := Consultar(r.Context(), pool, tenant, id)
		switch {
		case errors.Is(err, conversa.ErrNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		case err != nil:
			falhar(w, r, "consultar processos", err)
		case !c.Confirmado:
			sessao.Problema(w, http.StatusForbidden, "cpf ainda nao confirmado nesta conversa")
		default:
			responder(w, map[string]any{"itens": c.Itens})
		}
	}
}
