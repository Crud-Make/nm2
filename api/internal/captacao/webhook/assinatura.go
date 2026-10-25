package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
)

// assinar monta X-Webhook-Assinatura: t=<segundos>,v1=<hex> com HMAC-SHA256(segredo, "t.idEntrega.corpo");
// com o segredo anterior ainda válido, leva um v1 para cada segredo.
func assinar(t int64, idEntrega string, corpo []byte, segredos [][]byte) string {
	ts := strconv.FormatInt(t, 10)
	partes := []string{"t=" + ts}
	for _, s := range segredos {
		mac := hmac.New(sha256.New, s)
		mac.Write([]byte(ts + "." + idEntrega + "."))
		mac.Write(corpo)
		partes = append(partes, "v1="+hex.EncodeToString(mac.Sum(nil)))
	}
	return strings.Join(partes, ",")
}
