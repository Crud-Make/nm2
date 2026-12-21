package historico

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// versaoChaveHMAC vai em chave_hmac_versao de cada registro (migration 0237); trocar a chave sobe este número.
const versaoChaveHMAC int16 = 1

// MinChaveHMAC é o tamanho mínimo da HISTORICO_HMAC_CHAVE já decodificada.
const MinChaveHMAC = 32

// ErrSemChaveHMAC diz que a carga não grava sem a chave (a rota responde 500 e loga esta mensagem, sem segredo).
var ErrSemChaveHMAC = errors.New("historico: chave do HMAC não configurada")

// UsarChaveHMAC liga a chave do hmac_linha_original (HISTORICO_HMAC_CHAVE decodificada). Guarda uma cópia.
func (m *Modulo) UsarChaveHMAC(chave []byte) error {
	if len(chave) < MinChaveHMAC {
		return fmt.Errorf("historico: chave do HMAC com %d bytes; mínimo %d", len(chave), MinChaveHMAC)
	}
	m.hmac = append([]byte(nil), chave...)
	return nil
}

// hmacHex é o HMAC-SHA256 em hex dos bytes crus da linha: sem a chave, quem lê o banco não testa candidatos.
func hmacHex(chave, b []byte) string {
	h := hmac.New(sha256.New, chave)
	h.Write(b) // hash.Hash.Write nunca devolve erro
	return hex.EncodeToString(h.Sum(nil))
}
