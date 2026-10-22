package whatsapp

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// A Meta assina os bytes crus: nunca recalcular a partir de JSON decodificado.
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

// Tokens ficam guardados só como sha256.
func hashToken(token string) []byte {
	soma := sha256.Sum256([]byte(token))
	return soma[:]
}

func mesmoToken(hashGuardado []byte, recebido string) bool {
	return subtle.ConstantTimeCompare(hashGuardado, hashToken(recebido)) == 1
}
