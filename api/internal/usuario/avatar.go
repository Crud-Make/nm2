package usuario

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

// corpoMaxAvatar é o corpo-max do contrato do PUT /v1/eu/avatar.
const corpoMaxAvatar = 256

// avatarValido é o enum AvatarDaPessoa (avatar-01 a avatar-12), o mesmo CHECK da coluna (migration 0233).
var avatarValido = regexp.MustCompile(`^avatar-(0[1-9]|1[0-2])$`)

// trocarAvatar é o PUT /v1/eu/avatar (spec 097): grava o avatar escolhido ou, com null, tira.
func (m *Modulo) trocarAvatar(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	avatar, ok := lerAvatar(w, r)
	if !ok {
		return
	}
	if avatar.Valid && !avatarValido.MatchString(avatar.String) {
		sessao.Problema(w, http.StatusUnprocessableEntity, "Avatar fora da lista")
		return
	}
	if _, err := db.New(m.pool).TrocarAvatar(r.Context(), db.TrocarAvatarParams{Avatar: avatar, TenantID: quem.TenantID, ID: quem.UsuarioID}); err != nil {
		falharConfig(w, r, "trocar avatar", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// lerAvatar exige só o campo avatar (texto ou null); corpo quebrado, campo faltando ou extra é 400.
func lerAvatar(w http.ResponseWriter, r *http.Request) (pgtype.Text, bool) {
	bruto, err := io.ReadAll(http.MaxBytesReader(w, r.Body, corpoMaxAvatar))
	var grande *http.MaxBytesError
	if errors.As(err, &grande) {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo acima de 256 bytes")
		return pgtype.Text{}, false
	}
	var campos map[string]json.RawMessage
	var texto *string
	if err != nil || json.Unmarshal(bruto, &campos) != nil || len(campos) != 1 || campos["avatar"] == nil ||
		json.Unmarshal(campos["avatar"], &texto) != nil {
		sessao.Problema(w, http.StatusBadRequest, "json invalido")
		return pgtype.Text{}, false
	}
	if texto == nil {
		return pgtype.Text{}, true
	}
	return pgtype.Text{String: *texto, Valid: true}, true
}
