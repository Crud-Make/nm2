package usuario

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

const corpoMaxLogin = 4096

type pedidoLogin struct {
	Usuario string `json:"usuario"` // spec 058, parte B: com ele, email e senha são ignorados
	Email   string `json:"email"`
	Senha   string `json:"senha"`
}

// entrar é o login; o cookie antigo que vier junto é ignorado e nasce sempre um token novo.
func (m *Modulo) entrar(w http.ResponseWriter, r *http.Request) {
	p, ok := lerPedido(w, r)
	if !ok {
		return
	}
	ip := ipDe(r)
	// O limite por IP vem antes do argon2, para a rajada não gastar CPU e memória.
	if esgotado, espera := m.porIP.Tentar(ip); esgotado {
		sessao.Recusar(w, espera)
		return
	}
	if nome := normalizarEmail(p.Usuario); nome != "" {
		token, u, err := m.autenticarPorNome(r.Context(), nome, ip)
		m.concluir(w, r, token, u, err)
		return
	}
	email := normalizarEmail(p.Email)
	if email == "" {
		email = m.emailRapido // spec 058: vazio aqui também, o autenticar não acha ninguém e dá o 401 de sempre
	}
	if esgotado, espera := m.falhas.Esgotado(email); esgotado {
		sessao.Recusar(w, espera)
		return
	}
	token, u, err := m.autenticar(r.Context(), email, p.Senha, ip)
	switch {
	case errors.Is(err, errCredenciais):
		m.falhas.Somar(email)
	case err == nil:
		m.falhas.Zerar(email)
	}
	m.concluir(w, r, token, u, err)
}

// concluir responde o login igual nos dois modos: 401 genérico, 500 ou o cookie com o /v1/eu.
func (m *Modulo) concluir(w http.ResponseWriter, r *http.Request, token string, u db.BuscarUsuarioPorEmailRow, err error) {
	if errors.Is(err, errCredenciais) {
		sessao.Problema(w, http.StatusUnauthorized, errCredenciais.Error())
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "login: autenticar", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	sessao.GravarCookie(w, token, prazoSessao)
	m.responderEu(r.Context(), w, u.TenantID, u.ID)
}

// lerPedido lê tudo antes de interpretar: corpo grande dá 413 mesmo quando o JSON já começa inválido.
func lerPedido(w http.ResponseWriter, r *http.Request) (pedidoLogin, bool) {
	var p pedidoLogin
	bruto, err := io.ReadAll(http.MaxBytesReader(w, r.Body, corpoMaxLogin))
	var grande *http.MaxBytesError
	switch {
	case errors.As(err, &grande):
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo acima de 4 KB")
		return p, false
	case err != nil:
		sessao.Problema(w, http.StatusBadRequest, "corpo ilegivel")
		return p, false
	case json.Unmarshal(bruto, &p) != nil:
		sessao.Problema(w, http.StatusBadRequest, "json invalido")
		return p, false
	}
	return p, true
}

// normalizarEmail guarda e busca o e-mail sempre minúsculo e sem espaços nas pontas.
func normalizarEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ipDe é o IP de quem chama, com o X-Forwarded-For do Caddy (sessao.IPDoCliente).
func ipDe(r *http.Request) string { return sessao.IPDoCliente(r) }
