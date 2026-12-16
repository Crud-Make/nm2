package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// GET /v1/conexoes/drive/situacao: conta, arquivos sincronizados e indexados na base, último sincronizado e erro.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		m, err := moduloDrive(d.cfg, d.pool, d.m.base)
		if err != nil {
			slog.Error("drive situacao: chave de cifra", "erro", err)
			return nil
		}
		h := func(w http.ResponseWriter, r *http.Request) {
			tenant, _ := sessao.TenantID(r.Context())
			s, err := m.VerSituacao(r.Context(), tenant)
			if err != nil {
				slog.ErrorContext(r.Context(), "drive situacao", "erro", err)
				sessao.Problema(w, http.StatusInternalServerError, "erro interno")
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(s)
		}
		return []rota.Rota{{Metodo: http.MethodGet, Caminho: "/v1/conexoes/drive/situacao",
			Handler: sessao.Proteger(d.usuarios.Validador(), sessao.Admin, limite.Novo(120, time.Minute), h)}}
	})
}
