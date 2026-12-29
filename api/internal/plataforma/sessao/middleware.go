package sessao

import (
	"context"
	"encoding/hex"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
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
		r = r.WithContext(ComIdentidade(r.Context(), id))
		// O net/http só apaga os temporários do request original; o formulário lido aqui fica na cópia.
		defer func() {
			if r.MultipartForm != nil {
				if err := r.MultipartForm.RemoveAll(); err != nil {
					slog.ErrorContext(r.Context(), "sessao: apagar temporarios do envio", "erro", err)
				}
			}
		}()
		h(w, r)
	}
}

// LimitarPorIP aplica o limite pelo IP de quem chama, para rota sem sessão (x-limites "por ip").
func LimitarPorIP(lim *limite.Contador, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if esgotado, espera := lim.Tentar(IPDoCliente(r)); esgotado {
			Recusar(w, espera)
			return
		}
		h(w, r)
	}
}

// IPDoCliente é o IP de quem chama. Em produção o Caddy repassa do 127.0.0.1 (infra/vps/Caddyfile), então só a
// conexão de loopback tem o X-Forwarded-For confiado, e dele vale o último valor, o que o Caddy acrescentou; os
// anteriores vêm do cliente e podem ser forjados. Fora do loopback o cabeçalho é ignorado.
func IPDoCliente(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	if a, err := netip.ParseAddr(ip); err != nil || !a.IsLoopback() {
		return ip
	}
	xff := r.Header.Values("X-Forwarded-For")
	if len(xff) == 0 {
		return ip
	}
	partes := strings.Split(xff[len(xff)-1], ",")
	ultimo, err := netip.ParseAddr(strings.TrimSpace(partes[len(partes)-1]))
	if err != nil {
		return ip
	}
	return ultimo.String()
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

// LimitarCorpo recusa com 413 o corpo declarado acima do x-limites corpo-max antes da sessão; o MaxBytesReader pega
// o que mente no tamanho.
func LimitarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maximo)
		h(w, r)
	}
}
