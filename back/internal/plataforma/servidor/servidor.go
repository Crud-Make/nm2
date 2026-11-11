// Package servidor monta as rotas HTTP da plataforma: saúde e versão.
package servidor

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
)

// pinger é a fronteira com o banco; no teste entra um falso.
type pinger interface {
	Ping(ctx context.Context) error
}

// New junta as rotas da plataforma e as dos módulos num mux só, para tudo passar pelo mesmo servidor.
func New(banco pinger, versao string, dosModulos ...rota.Rota) http.Handler {
	mux := http.NewServeMux()
	for _, r := range append(rotas(banco, versao), dosModulos...) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	// CSRF (spec 002, cenário 23): método que grava vindo de outra origem leva 403 antes de tocar no banco.
	// Pedido sem Origin e sem Sec-Fetch-Site (a Meta, um curl) passa: não carrega cookie de navegador.
	return http.NewCrossOriginProtection().Handler(mux)
}

func rotas(banco pinger, versao string) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/healthz", Handler: func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}},
		{Metodo: http.MethodGet, Caminho: "/readyz", Handler: func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := banco.Ping(ctx); err != nil {
				slog.WarnContext(ctx, "readyz: banco indisponível", "erro", err)
				http.Error(w, "banco indisponível", http.StatusServiceUnavailable)
				return
			}
			w.WriteHeader(http.StatusOK)
		}},
		{Metodo: http.MethodGet, Caminho: "/version", Handler: func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, versao) // falha de escrita aqui só significa que o cliente já foi embora
		}},
	}
}
