package drive

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const destino = "/conexoes?aberto=drive&drive="

// Rotas entrega as rotas da conexão do Drive (spec 076), só do admin.
func (m *Modulo) Rotas(v sessao.Validador) []rota.Rota {
	admin := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(porMinuto, time.Minute), h)
	}
	const base = "/v1/conexoes/drive"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: base, Handler: admin(120, m.verHTTP)},
		{Metodo: http.MethodDelete, Caminho: base, Handler: admin(10, m.desconectarHTTP)},
		{Metodo: http.MethodPost, Caminho: base + "/autorizar", Handler: admin(10, m.autorizarHTTP)},
		{Metodo: http.MethodGet, Caminho: base + "/retorno", Handler: logarChegada(admin(10, m.retornoHTTP))},
	}
}

func (m *Modulo) verHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	out, err := m.Ver(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "ver drive", err)
		return
	}
	responder(w, out)
}

func (m *Modulo) autorizarHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	url, err := m.Autorizar(quem)
	if errors.Is(err, errDesligado) {
		sessao.Problema(w, http.StatusServiceUnavailable, "drive nao configurado neste servidor")
		return
	}
	responder(w, map[string]string{"url": url})
}

// retornoHTTP é a volta do Google: o front só vê /conexoes?drive=ok|erro.
func (m *Modulo) retornoHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	c := r.URL.Query()
	if err := m.conferirState(quem, c.Get("state")); err != nil {
		slog.WarnContext(r.Context(), "drive retorno: state invalido", "tenant_id", quem.TenantID.String())
		sessao.Problema(w, http.StatusBadRequest, "state invalido")
		return
	}
	fim := destino + "ok"
	if c.Get("error") != "" || c.Get("code") == "" {
		slog.WarnContext(r.Context(), "drive retorno: google negou ou sem code", "erro_google", c.Get("error"))
		fim = destino + "erro"
	} else if err := m.Conectar(r.Context(), quem.TenantID, c.Get("code")); err != nil {
		slog.WarnContext(r.Context(), "drive retorno: troca do code ou gravacao falhou", "erro", err)
		fim = destino + "erro"
	} else {
		// A primeira rodada sai na hora, sem esperar o job de 5 min; o pedido acaba antes, daí o contexto próprio.
		go func() {
			ctx, cancelar := context.WithTimeout(context.WithoutCancel(r.Context()), 4*time.Minute)
			defer cancelar()
			if err := m.Importar(ctx); err != nil {
				slog.ErrorContext(ctx, "drive: primeira importação falhou", "erro", err)
			}
		}()
	}
	http.Redirect(w, r, fim, http.StatusFound)
}

func (m *Modulo) desconectarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	if err := m.Desconectar(r.Context(), tenant); err != nil {
		falhar(w, r, "desconectar drive", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func responder(w http.ResponseWriter, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("drive: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar loga o erro interno e responde 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "drive: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}

// logarChegada registra a volta do Google antes da sessão: sem isso, um 401/403/429 do middleware some sem rastro.
func logarChegada(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, errCookie := r.Cookie(sessao.NomeCookie)
		slog.InfoContext(r.Context(), "drive retorno: chegou", "com_cookie", errCookie == nil,
			"com_code", r.URL.Query().Has("code"), "erro_google", r.URL.Query().Get("error"))
		h(w, r)
	}
}

// dominio mascara o endereço para o log: só o que vem depois do @.
func dominio(endereco string) string { _, d, _ := strings.Cut(endereco, "@"); return d }
