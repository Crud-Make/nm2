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

// Rota é uma entrada do router. A lista de rotas é o que o teste do inventário compara com o contrato
// (contrato/openapi.yaml): rota registrada aqui e ausente lá, ou o contrário, reprova o build.
type Rota struct {
	Metodo  string
	Caminho string
	Handler http.HandlerFunc
}

func Novo(banco pinger, versao string) http.Handler {
	mux := http.NewServeMux()
	for _, r := range rotas(banco, versao) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	return mux
}

func rotas(banco pinger, versao string) []Rota {
	return []Rota{
		{http.MethodGet, "/healthz", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}},
		{http.MethodGet, "/readyz", func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := banco.Ping(ctx); err != nil {
				slog.WarnContext(ctx, "readyz: banco indisponível", "erro", err)
				http.Error(w, "banco indisponível", http.StatusServiceUnavailable)
				return
			}
			w.WriteHeader(http.StatusOK)
		}},
		{http.MethodGet, "/version", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, versao) // falha de escrita aqui só significa que o cliente já foi embora
		}},
	}
}
