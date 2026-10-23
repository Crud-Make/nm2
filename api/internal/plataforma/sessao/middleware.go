package sessao

import (
	"context"
	"encoding/hex"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
)

// Validador acha a sessão pelo hash do token numa consulta só; quem implementa é o módulo usuario.
type Validador interface {
	Validar(ctx context.Context, tokenHash []byte) (Identidade, error)
}

// Proteger exige sessão válida, aplica o limite por sessão e confere o papel mínimo antes do handler.
func Proteger(v Validador, minimo Papel, lim *limite.Contador, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(NomeCookie)
		if err != nil || cookie.Value == "" {
			Problema(w, http.StatusUnauthorized, "sessao ausente")
			return
		}
		hash := HashToken(cookie.Value)
		// O limite vem antes do banco, para a rajada não virar carga de consulta.
		if esgotado, espera := lim.Tentar(hex.EncodeToString(hash)); esgotado {
			Recusar(w, espera)
			return
		}
		id, err := v.Validar(r.Context(), hash)
		if errors.Is(err, ErrSemSessao) {
			ApagarCookie(w)
			Problema(w, http.StatusUnauthorized, "sessao invalida")
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "sessao: validar", "erro", err)
			Problema(w, http.StatusInternalServerError, "erro interno")
			return
		}
		if !id.Papel.Alcanca(minimo) {
			Problema(w, http.StatusForbidden, "papel insuficiente")
			return
		}
		h(w, r.WithContext(ComIdentidade(r.Context(), id)))
	}
}

// LimitarPorIP aplica o limite pelo IP de quem chama, para rota sem sessão (x-limites "por ip").
func LimitarPorIP(lim *limite.Contador, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		if esgotado, espera := lim.Tentar(ip); esgotado {
			Recusar(w, espera)
			return
		}
		h(w, r)
	}
}

// Recusar responde 429 com Retry-After arredondado para cima.
func Recusar(w http.ResponseWriter, espera time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(int(espera.Seconds())+1))
	Problema(w, http.StatusTooManyRequests, "muitas tentativas")
}

// Problema escreve um Problem Details (RFC 9457) com título fixo, sem detalhe interno.
func Problema(w http.ResponseWriter, status int, titulo string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	// O título é sempre uma constante do código, sem aspas: dispensa o encoder.
	_, _ = w.Write([]byte(`{"status":` + strconv.Itoa(status) + `,"title":"` + titulo + `"}`)) // cliente que já foi embora não é erro
}
