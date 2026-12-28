package config

import (
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// minHistoricoHMAC é o mínimo da HISTORICO_HMAC_CHAVE decodificada (spec 094: HMAC da linha original).
const minHistoricoHMAC = 32

// historicoHMAC lê a HISTORICO_HMAC_CHAVE (base64): vazia, o histórico não carrega; curta, inválida ou igual à
// CHAVE_CIFRA, o servidor não sobe. A mensagem nunca leva o valor.
func historicoHMAC(valor, chaveCifra string) ([]byte, error) {
	valor = strings.TrimSpace(valor)
	if valor == "" {
		return nil, nil
	}
	chave, err := base64.StdEncoding.DecodeString(valor)
	if err != nil {
		return nil, errors.New("HISTORICO_HMAC_CHAVE inválida: use base64 de no mínimo 32 bytes")
	}
	if len(chave) < minHistoricoHMAC {
		return nil, fmt.Errorf("HISTORICO_HMAC_CHAVE curta: %d bytes, o mínimo é %d", len(chave), minHistoricoHMAC)
	}
	if igualCifra(valor, chave, chaveCifra) {
		return nil, errors.New("HISTORICO_HMAC_CHAVE não pode ser igual à CHAVE_CIFRA: gere uma chave própria")
	}
	return chave, nil
}

// igualCifra compara o texto e os bytes decodificados com a CHAVE_CIFRA, em tempo constante.
func igualCifra(valor string, chave []byte, chaveCifra string) bool {
	chaveCifra = strings.TrimSpace(chaveCifra)
	if chaveCifra == "" {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(valor), []byte(chaveCifra)) == 1 {
		return true
	}
	cifra, err := base64.StdEncoding.DecodeString(chaveCifra)
	return err == nil && subtle.ConstantTimeCompare(chave, cifra) == 1
}
