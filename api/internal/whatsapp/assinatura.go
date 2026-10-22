package whatsapp

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// assinaturaValida confere o X-Hub-Signature-256: HMAC-SHA256 dos bytes crus do corpo com o app secret.
func assinaturaValida(segredo, corpo []byte, cabecalho string) bool {
	hexa, ok := strings.CutPrefix(cabecalho, "sha256=")
	if !ok {
		return false
	}
	recebida, err := hex.DecodeString(hexa)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, segredo)
	mac.Write(corpo)
	return hmac.Equal(recebida, mac.Sum(nil))
}

// hashToken é como tokens ficam guardados: o sha256, nunca o valor em claro.
func hashToken(token string) []byte {
	soma := sha256.Sum256([]byte(token))
	return soma[:]
}

func mesmoToken(hashGuardado []byte, recebido string) bool {
	return subtle.ConstantTimeCompare(hashGuardado, hashToken(recebido)) == 1
}
