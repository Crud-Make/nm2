package evolution

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func (m *Modulo) situacaoHTTP(w http.ResponseWriter, r *http.Request) {
	m.responder(w, r, http.StatusOK, m.Situacao)
}

func (m *Modulo) conectarHTTP(w http.ResponseWriter, r *http.Request) {
	m.responder(w, r, http.StatusOK, m.Conectar)
}

func (m *Modulo) desconectarHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	if err := m.Desconectar(r.Context(), quem.TenantID); err != nil {
		falhar(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m *Modulo) responder(w http.ResponseWriter, r *http.Request, status int, f func(context.Context, pgtype.UUID) (Situacao, error)) {
	quem, _ := sessao.Ler(r.Context())
	s, err := f(r.Context(), quem.TenantID)
	if err != nil {
		falhar(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(s); err != nil {
		slog.WarnContext(r.Context(), "evolution: escrever resposta", "erro", err)
	}
}

// falhar: sem config é 503; a Evolution recusando ou fora do ar é 502.
func falhar(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "evolution: conexão", "erro", err)
	if errors.Is(err, ErrSemConfig) {
		sessao.Problema(w, http.StatusServiceUnavailable, "Evolution não configurada no servidor")
		return
	}
	sessao.Problema(w, http.StatusBadGateway, "A Evolution não respondeu; tente de novo")
}
