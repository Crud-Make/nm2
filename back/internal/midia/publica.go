package midia

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// validadePublica é o tempo que a Meta tem para buscar o arquivo no envio pelo Instagram.
const validadePublica = 10 * time.Minute

// tamanhoCarga: tenant (16) + mensagem (16) + expiração em segundos Unix (8).
const tamanhoCarga = 16 + 16 + 8

// URLPublica é o link efêmero que o envio pelo Instagram passa na payload.url (Login do Instagram não tem upload).
func (m *Modulo) URLPublica(tenant, mensagemID pgtype.UUID) string {
	return m.urlPublica + "/v1/midias-publicas/" + m.assinar(tenant, mensagemID, time.Now().Add(validadePublica))
}

func (m *Modulo) assinar(tenant, mensagemID pgtype.UUID, expira time.Time) string {
	carga := make([]byte, 0, tamanhoCarga+sha256.Size)
	carga = append(append(carga, tenant.Bytes[:]...), mensagemID.Bytes[:]...)
	carga = binary.BigEndian.AppendUint64(carga, uint64(expira.Unix())) //nolint:gosec // data no futuro, sempre positiva
	mac := hmac.New(sha256.New, m.chave)
	mac.Write(carga)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(carga))
}

// conferir devolve o tenant e a mensagem do token; inválido ou vencido dá ok falso.
func (m *Modulo) conferir(token string, agora time.Time) (tenant, mensagem pgtype.UUID, ok bool) {
	bruto, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(bruto) != tamanhoCarga+sha256.Size {
		return tenant, mensagem, false
	}
	carga, recebido := bruto[:tamanhoCarga], bruto[tamanhoCarga:]
	mac := hmac.New(sha256.New, m.chave)
	mac.Write(carga)
	if !hmac.Equal(recebido, mac.Sum(nil)) {
		return tenant, mensagem, false
	}
	if agora.Unix() > int64(binary.BigEndian.Uint64(carga[32:])) { //nolint:gosec // assinado por nós, cabe em int64
		return tenant, mensagem, false
	}
	tenant = pgtype.UUID{Bytes: [16]byte(carga[:16]), Valid: true}
	mensagem = pgtype.UUID{Bytes: [16]byte(carga[16:32]), Valid: true}
	return tenant, mensagem, true
}

// BaixarPublica é o GET /v1/midias-publicas/{token}: sem sessão; token inválido ou vencido dá 404.
func (m *Modulo) BaixarPublica(w http.ResponseWriter, r *http.Request) {
	tenant, mensagem, ok := m.conferir(r.PathValue("token"), time.Now())
	if !ok {
		sessao.Problema(w, http.StatusNotFound, "midia nao encontrada")
		return
	}
	m.servir(w, r, tenant, mensagem, false)
}
