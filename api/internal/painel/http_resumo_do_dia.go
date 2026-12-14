package painel

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Rotas devolve GET (lê o do dia) e POST (refaz) /v1/painel/resumo-do-dia.
func (s *Resumidor) Rotas(v sessao.Validador) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/painel/resumo-do-dia",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(60, time.Minute), s.http(false))},
		{Metodo: http.MethodPost, Caminho: "/v1/painel/resumo-do-dia",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(10, time.Minute), s.http(true))},
	}
}

func (s *Resumidor) http(refazer bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		res, err := s.Ver(r.Context(), quem, refazer)
		if err != nil {
			slog.ErrorContext(r.Context(), "painel: resumo do dia", "erro", err)
			sessao.Problema(w, http.StatusServiceUnavailable, "Não foi possível gerar o resumo agora")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(res); err != nil {
			slog.WarnContext(r.Context(), "painel: escrever resposta", "erro", err)
		}
	}
}
