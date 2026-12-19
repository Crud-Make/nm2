package captacao

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/captacao/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxEntrada é o corpo-max do contrato em POST /entrada/{token}.
const corpoMaxEntrada = 65536

// receberHTTP é o POST /entrada/{token}: público, o token é a única chave. Fonte pausada ou desconhecida é 404 igual.
func (m *Modulo) receberHTTP(w http.ResponseWriter, r *http.Request) {
	if !m.tokenPlausivel(w, r) {
		return
	}
	f, err := db.New(m.pool).FontePorToken(r.Context(), r.PathValue("token"))
	if errors.Is(err, pgx.ErrNoRows) {
		if r.ContentLength > corpoMaxEntrada { // o limite vale antes do token, como no webhook da Evolution
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "Corpo grande demais")
			return
		}
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return
	}
	if err != nil {
		falhar(w, r, "achar fonte", err)
		return
	}
	if !f.Ativa {
		m.recusar(w, r, f, http.StatusNotFound, "Fonte pausada")
		return
	}
	corpo, ok := m.lerCorpo(w, r, f)
	if !ok {
		return
	}
	if motivo := m.conferirAssinatura(f, corpo, r.Header.Get("X-Assinatura")); motivo != "" {
		m.recusar(w, r, f, http.StatusUnauthorized, motivo)
		return
	}
	lead, err := lerLead(r.Header.Get("Content-Type"), corpo)
	if err != nil {
		m.recusar(w, r, f, http.StatusBadRequest, "Corpo inválido")
		return
	}
	res, err := m.Receber(r.Context(), f, lead)
	if err != nil {
		falhar(w, r, "receber", err)
		return
	}
	if f.RedirecionarPara.Valid && strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
		http.Redirect(w, r, f.RedirecionarPara.String, http.StatusSeeOther)
		return
	}
	responder(w, http.StatusOK, map[string]any{"id": res.ID.String(), "repetido": res.Repetido})
}

func (m *Modulo) lerCorpo(w http.ResponseWriter, r *http.Request, f db.FontePorTokenRow) ([]byte, bool) {
	if r.ContentLength > corpoMaxEntrada {
		m.recusar(w, r, f, http.StatusRequestEntityTooLarge, "Corpo grande demais")
		return nil, false
	}
	corpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, corpoMaxEntrada))
	if err != nil {
		if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
			m.recusar(w, r, f, http.StatusRequestEntityTooLarge, "Corpo grande demais")
		} else {
			sessao.Problema(w, http.StatusBadRequest, "corpo ilegivel")
		}
		return nil, false
	}
	return corpo, true
}

// conferirAssinatura devolve o motivo da recusa, ou vazio quando a fonte não exige ou a assinatura confere.
func (m *Modulo) conferirAssinatura(f db.FontePorTokenRow, corpo []byte, assinatura string) string {
	if len(f.SegredoCifrado) == 0 {
		return ""
	}
	if assinatura == "" {
		return "Assinatura ausente"
	}
	segredo, err := m.cifra.Decifrar(f.SegredoCifrado, f.TenantID.Bytes[:])
	if err != nil {
		slog.Error("captacao: decifrar segredo", "fonte_id", f.ID.String(), "erro", err)
		return "Assinatura inválida"
	}
	mac := hmac.New(sha256.New, segredo)
	mac.Write(corpo)
	esperada := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(esperada), []byte(strings.ToLower(assinatura))) {
		return "Assinatura inválida"
	}
	return ""
}

func (m *Modulo) recusar(w http.ResponseWriter, r *http.Request, f db.FontePorTokenRow, status int, motivo string) {
	if err := m.registrarRecusa(r.Context(), f, motivo); err != nil {
		slog.ErrorContext(r.Context(), "captacao: registrar recusa", "erro", err)
	}
	sessao.Problema(w, status, titulosDaRecusa[status])
}

// tokenPlausivel barra sem consultar o banco o corpo grande (413), o excesso por token (429) e o token curto demais (404).
func (m *Modulo) tokenPlausivel(w http.ResponseWriter, r *http.Request) bool {
	// O token e a fonte são 1:1: contar por token limita a fonte sem consultar o banco.
	if esgotado, espera := m.entradas.Tentar(r.PathValue("token")); esgotado {
		sessao.Recusar(w, espera)
		return false
	}
	if len(r.PathValue("token")) < 32 {
		if r.ContentLength > corpoMaxEntrada {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return false
		}
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return false
	}
	return true
}

// titulosDaRecusa são os títulos da resposta pública: nunca dizem o motivo por dentro (a fonte pausada é 404 igual).
var titulosDaRecusa = map[int]string{
	http.StatusNotFound: "nao encontrado", http.StatusUnauthorized: "assinatura invalida",
	http.StatusBadRequest: "corpo invalido", http.StatusRequestEntityTooLarge: "corpo grande demais",
}
