package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 089: GET /v1/conexoes/drive/auditoria e GET|PUT /v1/conexoes/drive/pastas, só do admin.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		m, err := moduloDrive(d.cfg, d.pool, d.m.base)
		if err != nil {
			slog.Error("drive auditoria: chave de cifra", "erro", err)
			return nil
		}
		return rotasDriveAuditoria(d.usuarios.Validador(), m)
	})
}

func rotasDriveAuditoria(v sessao.Validador, m *drive.Modulo) []rota.Rota {
	admin := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(porMinuto, time.Minute), h)
	}
	const base = "/v1/conexoes/drive"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: base + "/auditoria", Handler: admin(10, auditarDriveHTTP(m))},
		{Metodo: http.MethodGet, Caminho: base + "/pastas", Handler: admin(120, verPastasDriveHTTP(m))},
		{Metodo: http.MethodPut, Caminho: base + "/pastas", Handler: admin(20, definirPastasDriveHTTP(m))},
	}
}

func auditarDriveHTTP(m *drive.Modulo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pasta := r.URL.Query().Get("pasta")
		if pasta == "" || len(pasta) > 500 {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Informe o link ou o id da pasta do Drive.")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		a, err := m.Auditar(r.Context(), tenant, pasta)
		if err != nil {
			falharDrive(w, r, "auditar", err)
			return
		}
		responderDrive(w, a)
	}
}

func verPastasDriveHTTP(m *drive.Modulo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		p, err := m.VerPastas(r.Context(), tenant)
		if err != nil {
			falharDrive(w, r, "ver pastas", err)
			return
		}
		responderDrive(w, p)
	}
}

func definirPastasDriveHTTP(m *drive.Modulo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var corpo struct {
			Pastas []string `json:"pastas"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&corpo); err != nil || corpo.Pastas == nil {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Envie as pastas: lista de links ou ids.")
			return
		}
		for _, p := range corpo.Pastas {
			if p == "" || len(p) > 500 {
				sessao.Problema(w, http.StatusUnprocessableEntity, "Cada pasta é um link ou id de até 500 caracteres.")
				return
			}
		}
		tenant, _ := sessao.TenantID(r.Context())
		p, err := m.DefinirPastas(r.Context(), tenant, corpo.Pastas)
		if err != nil {
			falharDrive(w, r, "definir pastas", err)
			return
		}
		responderDrive(w, p)
	}
}

// falharDrive traduz os erros do módulo para os status do contrato; o resto é 500 sem detalhe.
func falharDrive(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, drive.ErrDesconectado):
		sessao.Problema(w, http.StatusConflict, "Conecte o Google Drive primeiro.")
	case errors.Is(err, drive.ErrSemAcesso):
		sessao.Problema(w, http.StatusNotFound, "Não achei essa pasta no Drive conectado.")
	case errors.Is(err, drive.ErrPastaInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Isso não é link nem id de pasta do Google Drive.")
	case errors.Is(err, drive.ErrPastasDemais):
		sessao.Problema(w, http.StatusUnprocessableEntity, "No máximo 20 pastas permitidas.")
	case errors.Is(err, drive.ErrGoogleFora):
		slog.WarnContext(r.Context(), "drive "+onde+": google indisponível", "erro", err)
		sessao.Problema(w, http.StatusServiceUnavailable, "O Google Drive não respondeu. Tente de novo em alguns minutos.")
	default:
		slog.ErrorContext(r.Context(), "drive "+onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

func responderDrive(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
