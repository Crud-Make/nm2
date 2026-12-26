package usuario

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

type escritorio struct {
	ID      string `json:"id"`
	Nome    string `json:"nome"`
	LogoURL string `json:"logoUrl,omitempty"`
}

// respostaEu é o schema Eu do contrato; nunca leva senha_hash nem token.
type respostaEu struct {
	ID         string     `json:"id"`
	Nome       string     `json:"nome"`
	Email      string     `json:"email"`
	Papel      string     `json:"papel"`
	Dono       bool       `json:"donoPlataforma"`
	Areas      []string   `json:"areas"`
	FotoURL    string     `json:"fotoUrl,omitempty"`
	Avatar     string     `json:"avatar,omitempty"`
	Escritorio escritorio `json:"escritorio"`
}

// eu responde quem está logado, sempre filtrando pelo tenant da sessão.
func (m *Modulo) eu(w http.ResponseWriter, r *http.Request) {
	id, _ := sessao.Ler(r.Context()) // Proteger garante a identidade
	m.responderEu(r.Context(), w, id.TenantID, id.UsuarioID)
}

func (m *Modulo) responderEu(ctx context.Context, w http.ResponseWriter, tenantID, usuarioID pgtype.UUID) {
	u, err := db.New(m.pool).BuscarUsuario(ctx, db.BuscarUsuarioParams{TenantID: tenantID, ID: usuarioID})
	if err != nil {
		slog.ErrorContext(ctx, "eu: buscar", "erro", err, "tenant_id", tenantID.String())
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(respostaEu{ // cliente que já foi embora não é erro
		ID: u.ID.String(), Nome: u.Nome, Email: u.Email, Papel: u.Papel, Areas: semNulo(u.Areas), Dono: m.validador.donos[strings.ToLower(u.Email)],
		FotoURL: urlVersionada("/v1/eu/foto", u.FotoMidia), Avatar: u.Avatar.String,
		Escritorio: escritorio{ID: tenantID.String(), Nome: u.TenantNome, LogoURL: urlVersionada("/v1/escritorio/logo", u.LogoMidia)},
	})
}

// URLDaFoto é o GET /v1/usuarios/{id}/foto com versão, como o fotoUrl do Eu (spec 097: linha do ranking); sem foto, vazio.
func URLDaFoto(usuario, midia pgtype.UUID) string {
	return urlVersionada("/v1/usuarios/"+usuario.String()+"/foto", midia)
}

// urlVersionada põe o id da mídia na URL para o navegador não mostrar a imagem velha do cache; sem imagem, vazio.
func urlVersionada(caminho string, midia pgtype.UUID) string {
	if !midia.Valid {
		return ""
	}
	return caminho + "?v=" + midia.String()
}
