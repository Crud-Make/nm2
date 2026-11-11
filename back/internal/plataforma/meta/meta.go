// Package meta tem o que os webhooks da Meta (WhatsApp e Instagram) compartilham: corpo, assinatura e token.
package meta

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
)

// CorpoMax é estimado: a Meta não documenta o tamanho de um lote de 1000 atualizações; ajustar medindo.
const CorpoMax = 3 << 20

// LerCorpo responde 413 ou 400 e devolve false quando o corpo não pode ser lido.
func LerCorpo(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	corpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, CorpoMax))
	if err == nil {
		return corpo, true
	}
	var grande *http.MaxBytesError
	if errors.As(err, &grande) {
		http.Error(w, "corpo grande demais", http.StatusRequestEntityTooLarge)
		return nil, false
	}
	http.Error(w, "corpo ilegível", http.StatusBadRequest)
	return nil, false
}

// AssinaturaValida confere o X-Hub-Signature-256 sobre os bytes crus: nunca recalcular a partir de JSON decodificado.
func AssinaturaValida(segredo, corpo []byte, cabecalho string) bool {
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

// HashToken é como tokens ficam guardados: só o sha256.
func HashToken(token string) []byte {
	soma := sha256.Sum256([]byte(token))
	return soma[:]
}

// MesmoToken compara em tempo constante para o tempo de resposta não vazar o token.
func MesmoToken(hashGuardado []byte, recebido string) bool {
	return subtle.ConstantTimeCompare(hashGuardado, HashToken(recebido)) == 1
}
