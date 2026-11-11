package contato

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// rotaDesbloquear é o POST /v1/contatos/{id}/desbloquear: só o admin libera quem pediu para parar.
func rotaDesbloquear(v sessao.Validador, pool *pgxpool.Pool) rota.Rota {
	h := sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), func(w http.ResponseWriter, r *http.Request) {
		desbloquearHTTP(w, r, pool)
	})
	return rota.Rota{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/desbloquear", Handler: h}
}

func desbloquearHTTP(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, "contato nao encontrado")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	err := pgx.BeginFunc(r.Context(), pool, func(tx pgx.Tx) error {
		return Desbloquear(r.Context(), tx, quem.TenantID, id, quem.UsuarioID)
	})
	if errors.Is(err, ErrNaoEncontrado) {
		sessao.Problema(w, http.StatusNotFound, "contato nao encontrado")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "contatos: desbloquear", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"id": id.String(), "bloqueado": false}); err != nil {
		slog.Warn("contatos: escrever resposta", "erro", err) // cliente que já foi embora
	}
}
