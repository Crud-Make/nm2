package painel

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Rotas entrega o Meu Painel Empresarial (spec 049-A) com sessão, papel e o limite por sessão do contrato.
func Rotas(v sessao.Validador, b Banco, nomes Nomes) []rota.Rota {
	return []rota.Rota{{Metodo: http.MethodGet, Caminho: "/v1/painel/empresarial",
		Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), empresarialHTTP(b, nomes))}}
}

func empresarialHTTP(b Banco, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		periodo := r.URL.Query().Get("periodo")
		if periodo == "" {
			periodo = financeiro.Mensal
		}
		if periodo != financeiro.Mensal && periodo != financeiro.Semanal {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Período inválido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		p, err := VerEmpresarial(r.Context(), b, nomes, quem, periodo, time.Now())
		if err != nil {
			slog.ErrorContext(r.Context(), "painel: ver empresarial", "erro", err)
			sessao.Problema(w, http.StatusServiceUnavailable, "Não foi possível carregar o painel agora")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(p); err != nil {
			slog.WarnContext(r.Context(), "painel: escrever resposta", "erro", err)
		}
	}
}
