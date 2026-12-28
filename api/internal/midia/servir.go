package midia

import (
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Baixar é o GET /v1/mensagens/{id}/midia: o arquivo só do tenant da sessão (spec 005, cenários 16 a 18).
func (m *Modulo) Baixar(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	var mensagem pgtype.UUID
	if err := mensagem.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "midia nao encontrada")
		return
	}
	m.servir(w, r, tenant, mensagem, r.URL.Query().Get("baixar") == "true")
}

// ServirDaMensagem serve a mídia da mensagem a outro módulo que já conferiu o recurso pedido (o comprovante, spec 038-D).
func (m *Modulo) ServirDaMensagem(w http.ResponseWriter, r *http.Request, tenant, mensagem pgtype.UUID) {
	m.servir(w, r, tenant, mensagem, false)
}

// servir responde com o arquivo; Range e If-None-Match ficam com o http.ServeContent (player de áudio e vídeo).
func (m *Modulo) servir(w http.ResponseWriter, r *http.Request, tenant, mensagem pgtype.UUID, anexo bool) {
	md, err := db.New(m.pool).MidiaDaMensagem(r.Context(), db.MidiaDaMensagemParams{TenantID: tenant, MensagemID: mensagem})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		sessao.Problema(w, http.StatusNotFound, "midia nao encontrada")
		return
	case err != nil:
		falhar(w, r, "buscar midia", err)
		return
	case md.Estado == estadoBaixando:
		sessao.Problema(w, http.StatusConflict, "midia ainda baixando")
		return
	case md.Estado != estadoDisponivel:
		sessao.Problema(w, http.StatusConflict, "midia indisponivel")
		return
	}
	f, err := m.arquivos.Abrir(tenant.String(), md.ID.String())
	if err != nil {
		falhar(w, r, "abrir midia", err)
		return
	}
	defer f.Close() //nolint:errcheck // só leitura
	cabecalhos(w.Header(), md, anexo)
	http.ServeContent(w, r, "", time.Time{}, f)
}

// cabecalhos: o arquivo veio de fora; o navegador nunca o executa como página nesta origem.
func cabecalhos(h http.Header, md db.MidiaDaMensagemRow, anexo bool) {
	h.Set("Content-Type", md.Mime)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	// quem serve conteúdo que muda no mesmo endereço define o próprio antes (a pasta do cliente)
	if h.Get("Cache-Control") == "" {
		h.Set("Cache-Control", "private, max-age=86400")
	}
	h.Set("ETag", `"`+md.Sha256.String+`"`)
	disposicao := "inline"
	if anexo || !exibivel(md.Mime) {
		disposicao = "attachment"
	}
	if f := mime.FormatMediaType(disposicao, map[string]string{"filename": md.NomeArquivo.String}); md.NomeArquivo.Valid && f != "" {
		disposicao = f
	}
	h.Set("Content-Disposition", disposicao)
}

// exibivel é o que a tela mostra no próprio chat; o resto (documento) sempre baixa.
func exibivel(m string) bool {
	return m == "image/jpeg" || m == "image/png" || strings.HasPrefix(m, "video/") ||
		strings.HasPrefix(m, "audio/")
}

// falhar loga o erro interno e responde 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "midia: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
