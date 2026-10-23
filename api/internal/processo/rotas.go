package processo

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Rotas entrega as rotas da aba Movimentações (spec 004, parte B), protegidas por sessão, papel e limite por sessão.
func Rotas(v sessao.Validador, pool *pgxpool.Pool) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/movimentacoes", Handler: proteger(240, listarHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/movimentacoes/{id}", Handler: proteger(240, verHTTP(pool))},
		{Metodo: http.MethodPut, Caminho: "/v1/processos/{id}/contato", Handler: limitarCorpo(proteger(60, ligarHTTP(pool)))},
	}
}

// limitarCorpo recusa com 413 o corpo grande antes da sessão.
func limitarCorpo(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxLigar {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}

// idDaRota lê o {id}; malformado responde 404, como o que não existe no tenant.
func idDaRota(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return id, false
	}
	return id, true
}

func responder(w http.ResponseWriter, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("processo: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar loga o erro interno e responde 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "processo: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
