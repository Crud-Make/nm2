package whatsapp

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"

	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxNumero é o corpo-max do contrato no cadastro do número.
const corpoMaxNumero = 4096

// idDaMeta é o formato dos ids da WABA e do número: só dígitos.
var idDaMeta = regexp.MustCompile(`^[0-9]{5,32}$`)

// conectarNumeroHTTP é o POST /v1/conexoes/whatsapp/numeros; 413 vem antes da sessão.
func (e *Envio) conectarNumeroHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		WabaID        string `json:"wabaId"`
		PhoneNumberID string `json:"phoneNumberId"`
		Token         string `json:"token"`
	}
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxNumero)).Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	p := PedidoNumero{WabaID: strings.TrimSpace(corpo.WabaID), PhoneNumberID: strings.TrimSpace(corpo.PhoneNumberID), Token: strings.TrimSpace(corpo.Token)}
	if err != nil || !idDaMeta.MatchString(p.WabaID) || !idDaMeta.MatchString(p.PhoneNumberID) ||
		len(p.Token) < 20 || len(p.Token) > 1024 || strings.ContainsAny(p.Token, " \t\r\n") {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	n, err := e.ConectarNumero(r.Context(), quem.TenantID, p)
	switch {
	case err == nil:
		escrever(w, http.StatusCreated, "application/json", n)
	case errors.Is(err, ErrNumeroJaConectado):
		sessao.Problema(w, http.StatusConflict, "numero ja conectado")
	case errors.Is(err, meta.ErrTokenRecusado):
		sessao.Problema(w, http.StatusUnprocessableEntity, "a Meta recusou o token")
	case errors.Is(err, meta.ErrTokenOutraConta):
		sessao.Problema(w, http.StatusUnprocessableEntity, "o numero nao e desta conta")
	case errors.Is(err, meta.ErrMetaFora):
		sessao.Problema(w, http.StatusServiceUnavailable, "meta indisponivel")
	default:
		slog.ErrorContext(r.Context(), "conectar número do whatsapp", "erro", err) // o token não entra em erro nenhum
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

// limitarCorpoNumero dá 413 pelo Content-Length antes da sessão, como nas outras rotas de token.
func limitarCorpoNumero(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxNumero {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}
