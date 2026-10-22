// Package servidor monta as rotas HTTP da plataforma: saúde e versão.
package servidor

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// pinger é o que o /readyz precisa do banco; no teste entra um falso.
type pinger interface {
	Ping(ctx context.Context) error
}

func Novo(banco pinger, versao string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := banco.Ping(ctx); err != nil {
			slog.WarnContext(ctx, "readyz: banco indisponível", "erro", err)
			http.Error(w, "banco indisponível", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, versao) // falha de escrita aqui só significa que o cliente já foi embora
	})
	return mux
}
