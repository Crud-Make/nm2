package painel

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// semanaHTTP é o GET /v1/painel/semana (spec 088): os quatro quadros na visão de quem pergunta.
func semanaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		s, err := VerSemana(r.Context(), b, quem, time.Now())
		if err != nil {
			slog.ErrorContext(r.Context(), "painel: ver semana", "erro", err)
			sessao.Problema(w, http.StatusServiceUnavailable, "Não foi possível carregar a semana agora")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(s); err != nil {
			slog.WarnContext(r.Context(), "painel: escrever resposta", "erro", err)
		}
	}
}
