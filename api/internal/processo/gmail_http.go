package processo

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const destinoGmail = "/conexoes?aberto=gmail&gmail="

// RotasGmail entrega as rotas da conexão do Gmail (spec 067), ver é de todos, o resto só do admin.
func (m *Modulo) RotasGmail(v sessao.Validador) []rota.Rota {
	admin := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(porMinuto, time.Minute), h)
	}
	const base = "/v1/conexoes/gmail"
	// Ver é de todo o escritório: só admin via a conta conectada e os outros achavam que não havia Gmail.
	ver := sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), m.verGmailHTTP)
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: base, Handler: ver},
		{Metodo: http.MethodDelete, Caminho: base, Handler: admin(10, m.desconectarGmailHTTP)},
		{Metodo: http.MethodPost, Caminho: base + "/autorizar", Handler: admin(10, m.autorizarGmailHTTP)},
		{Metodo: http.MethodGet, Caminho: base + "/retorno", Handler: logarChegada(admin(10, m.retornoGmailHTTP))},
	}
}

func (m *Modulo) verGmailHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	out, err := m.VerGmail(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "ver gmail", err)
		return
	}
	responder(w, out)
}

func (m *Modulo) autorizarGmailHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	url, err := m.AutorizarGmail(quem)
	if errors.Is(err, errGmailDesligado) {
		sessao.Problema(w, http.StatusServiceUnavailable, "gmail nao configurado neste servidor")
		return
	}
	responder(w, map[string]string{"url": url})
}

// retornoGmailHTTP é a volta do Google: o front só vê /conexoes?gmail=ok|erro.
func (m *Modulo) retornoGmailHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	c := r.URL.Query()
	if err := m.conferirStateGmail(quem, c.Get("state")); err != nil {
		slog.WarnContext(r.Context(), "gmail retorno: state invalido", "tenant_id", quem.TenantID.String())
		sessao.Problema(w, http.StatusBadRequest, "state invalido")
		return
	}
	destino := destinoGmail + "ok"
	if c.Get("error") != "" || c.Get("code") == "" {
		slog.WarnContext(r.Context(), "gmail retorno: google negou ou sem code", "erro_google", c.Get("error"))
		destino = destinoGmail + "erro"
	} else if err := m.ConectarGmail(r.Context(), quem.TenantID, c.Get("code")); err != nil {
		slog.WarnContext(r.Context(), "gmail retorno: troca do code ou gravacao falhou", "erro", err)
		destino = destinoGmail + "erro"
	}
	http.Redirect(w, r, destino, http.StatusFound)
}

func (m *Modulo) desconectarGmailHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	if err := m.DesconectarGmail(r.Context(), tenant); err != nil {
		falhar(w, r, "desconectar gmail", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// logarChegada registra a volta do Google antes da sessão: sem isso, um 401/403/429 do middleware some sem rastro.
func logarChegada(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, errCookie := r.Cookie(sessao.NomeCookie)
		slog.InfoContext(r.Context(), "gmail retorno: chegou", "com_cookie", errCookie == nil,
			"com_code", r.URL.Query().Has("code"), "erro_google", r.URL.Query().Get("error"))
		h(w, r)
	}
}

// dominio mascara o endereço para o log: só o que vem depois do @.
func dominio(endereco string) string { _, d, _ := strings.Cut(endereco, "@"); return d }
