package recrutamento

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"regexp"
	"strings"
)

// ErrWhatsappInvalido é o número fora do Brasil ou sem DDD (cenário 2, 422).
var ErrWhatsappInvalido = errors.New("recrutamento: whatsapp inválido")

var soDigitos = regexp.MustCompile(`\D`)

// normalizarWhatsapp devolve o número em E.164 +55 com DDD (10 ou 11 dígitos depois do 55).
func normalizarWhatsapp(bruto string) (string, error) {
	s := strings.TrimSpace(bruto)
	estrangeiro := strings.HasPrefix(s, "+") && !strings.HasPrefix(s, "+55")
	d := soDigitos.ReplaceAllString(s, "")
	if strings.HasPrefix(s, "+55") || (len(d) > 11 && strings.HasPrefix(d, "55")) {
		d = d[2:]
	}
	if estrangeiro || len(d) < 10 || len(d) > 11 || d[0] == '0' {
		return "", ErrWhatsappInvalido
	}
	return "+55" + d, nil
}

// novoToken gera o token de 32 bytes do link; só o hash vai para o banco.
func novoToken() (token string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, hashToken(token), nil
}

// hashToken é o que se guarda e o que se busca.
func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}
