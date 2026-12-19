package drive

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// RotasAuditoria entrega GET /situacao, GET /auditoria e GET|PUT /pastas da conexão do Drive (specs 088 e 089), só do admin.
func (m *Modulo) RotasAuditoria(v sessao.Validador) []rota.Rota {
	admin := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(porMinuto, time.Minute), h)
	}
	const base = "/v1/conexoes/drive"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: base + "/situacao", Handler: admin(120, m.situacaoHTTP)},
		{Metodo: http.MethodGet, Caminho: base + "/auditoria", Handler: admin(10, m.auditarHTTP)},
		{Metodo: http.MethodGet, Caminho: base + "/pastas", Handler: admin(120, m.verPastasHTTP)},
		{Metodo: http.MethodPut, Caminho: base + "/pastas", Handler: sessao.LimitarCorpo(16<<10, admin(20, m.definirPastasHTTP))},
	}
}

func (m *Modulo) auditarHTTP(w http.ResponseWriter, r *http.Request) {
	pasta := r.URL.Query().Get("pasta")
	if pasta == "" || len(pasta) > 500 {
		sessao.Problema(w, http.StatusUnprocessableEntity, "Informe o link ou o id da pasta do Drive.")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	a, err := m.Auditar(r.Context(), tenant, pasta)
	if err != nil {
		falharAuditoria(w, r, "auditar", err)
		return
	}
	responder(w, a)
}

func (m *Modulo) verPastasHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	p, err := m.VerPastas(r.Context(), tenant)
	if err != nil {
		falharAuditoria(w, r, "ver pastas", err)
		return
	}
	responder(w, p)
}

func (m *Modulo) definirPastasHTTP(w http.ResponseWriter, r *http.Request) {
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
		falharAuditoria(w, r, "definir pastas", err)
		return
	}
	responder(w, p)
}

// falharAuditoria traduz os erros do módulo para os status do contrato; o resto é 500 sem detalhe.
func falharAuditoria(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrDesconectado):
		sessao.Problema(w, http.StatusConflict, "Conecte o Google Drive primeiro.")
	case errors.Is(err, ErrSemAcesso):
		sessao.Problema(w, http.StatusNotFound, "Não achei essa pasta no Drive conectado.")
	case errors.Is(err, ErrPastaInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Isso não é link nem id de pasta do Google Drive.")
	case errors.Is(err, ErrPastasDemais):
		sessao.Problema(w, http.StatusUnprocessableEntity, "No máximo 20 pastas permitidas.")
	case errors.Is(err, ErrGoogleFora):
		slog.WarnContext(r.Context(), "drive "+onde+": google indisponível", "erro", err)
		sessao.Problema(w, http.StatusServiceUnavailable, "O Google Drive não respondeu. Tente de novo em alguns minutos.")
	default:
		slog.ErrorContext(r.Context(), "drive "+onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

func (m *Modulo) situacaoHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	s, err := m.VerSituacao(r.Context(), tenant)
	if err != nil {
		slog.ErrorContext(r.Context(), "drive situacao", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	responder(w, s)
}
