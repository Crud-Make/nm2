package captacao

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const corpoMaxTrack = 4096

// rotasUtm são as rotas da spec 047-B: gerador logado (B1) e /track público (B2).
func (m *Modulo) rotasUtm(v sessao.Validador) []rota.Rota {
	p := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(60, time.Minute), h)
	}
	abrir := limite.Novo(60, time.Minute)
	enviar := limite.Novo(10, time.Hour)
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/links-utm", Handler: p(m.listarUtmHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/links-utm", Handler: corpoAte(corpoMaxTrack, p(m.criarUtmHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/publico/track/{codigo}", Handler: sessao.LimitarPorIP(abrir, m.abrirTrackHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/publico/track/{codigo}", Handler: corpoAte(corpoMaxTrack, sessao.LimitarPorIP(enviar, m.enviarTrackHTTP))},
	}
}

type linkUtmJSON struct {
	ID          string    `json:"id"`
	Codigo      string    `json:"codigo"`
	URL         string    `json:"url"`
	UtmSource   string    `json:"utmSource"`
	UtmMedium   string    `json:"utmMedium"`
	UtmCampaign string    `json:"utmCampaign"`
	UtmTerm     string    `json:"utmTerm,omitempty"`
	UtmContent  string    `json:"utmContent,omitempty"`
	WhatsApp    string    `json:"whatsapp"`
	Cliques     int64     `json:"cliques"`
	CriadoEm    time.Time `json:"criadoEm"`
}

func (m *Modulo) utmParaJSON(l LinkUtm) linkUtmJSON {
	return linkUtmJSON{
		ID: l.ID.String(), Codigo: l.Codigo, URL: m.URLDoLink(l.Codigo),
		UtmSource: l.UtmSource, UtmMedium: l.UtmMedium.String, UtmCampaign: l.UtmCampaign.String,
		UtmTerm: l.UtmTerm.String, UtmContent: l.UtmContent.String, WhatsApp: l.WhatsappE164,
		Cliques: l.Cliques, CriadoEm: l.CriadoEm.Time,
	}
}

// URLDoLink é a URL de rastreio para divulgar.
func (m *Modulo) URLDoLink(codigo string) string { return m.urlPublica + "/track?l=" + codigo }

func (m *Modulo) listarUtmHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	links, err := m.ListarLinksUtm(r.Context(), tenant)
	if err != nil {
		falharUtm(w, r, "listar links utm", err)
		return
	}
	itens := make([]linkUtmJSON, len(links))
	for i, l := range links {
		itens[i] = m.utmParaJSON(l)
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (m *Modulo) criarUtmHTTP(w http.ResponseWriter, r *http.Request) {
	var c struct {
		UtmSource, UtmMedium, UtmCampaign, UtmTerm, UtmContent, WhatsApp string
	}
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		sessao.Problema(w, http.StatusUnprocessableEntity, "corpo invalido")
		return
	}
	id, _ := sessao.Ler(r.Context())
	l, err := m.CriarLinkUtm(r.Context(), id.TenantID, NovoLinkUtm{
		Source: c.UtmSource, Medium: c.UtmMedium, Campaign: c.UtmCampaign, Term: c.UtmTerm,
		Content: c.UtmContent, WhatsApp: c.WhatsApp, CriadoPor: id.UsuarioID.String(),
	})
	if err != nil {
		falharUtm(w, r, "criar link utm", err)
		return
	}
	responder(w, http.StatusCreated, m.utmParaJSON(l))
}

func (m *Modulo) abrirTrackHTTP(w http.ResponseWriter, r *http.Request) {
	nome, err := m.AbrirTrack(r.Context(), r.PathValue("codigo"), ipDe(r))
	if err != nil {
		falharUtm(w, r, "abrir track", err)
		return
	}
	responder(w, http.StatusOK, map[string]string{"nomeEscritorio": nome})
}

func (m *Modulo) enviarTrackHTTP(w http.ResponseWriter, r *http.Request) {
	var c struct{ Nome, WhatsApp string }
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		sessao.Problema(w, http.StatusUnprocessableEntity, "corpo invalido")
		return
	}
	destino, err := m.EnviarTrack(r.Context(), r.PathValue("codigo"), c.Nome, c.WhatsApp)
	if err != nil {
		falharUtm(w, r, "enviar track", err)
		return
	}
	responder(w, http.StatusOK, map[string]string{"redirect": destino})
}

func falharUtm(w http.ResponseWriter, r *http.Request, onde string, err error) {
	var campo ErrCampo
	if errors.As(err, &campo) {
		sessao.Problema(w, http.StatusUnprocessableEntity, "campo invalido: "+campo.Campo)
		return
	}
	falhar(w, r, onde, err)
}

// corpoAte dá 413 antes da sessão e corta a leitura no limite.
func corpoAte(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maximo)
		h(w, r)
	}
}

// ipDe é o IP de quem chama, com o X-Forwarded-For do Caddy (sessao.IPDoCliente).
func ipDe(r *http.Request) string { return sessao.IPDoCliente(r) }
