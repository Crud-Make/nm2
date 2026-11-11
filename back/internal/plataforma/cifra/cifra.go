// Package cifra guarda segredo de terceiros (token OAuth) cifrado com AES-256-GCM.
package cifra

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
)

// Cifra cifra e decifra com uma chave só, vinda do ambiente.
type Cifra struct {
	aead cipher.AEAD
}

// New recebe a chave em base64 como está no ambiente; precisa ter 32 bytes (AES-256).
func New(chaveBase64 string) (*Cifra, error) {
	chave, err := base64.StdEncoding.DecodeString(chaveBase64)
	if err != nil {
		return nil, fmt.Errorf("chave de cifra em base64 inválido: %w", err)
	}
	if len(chave) != 32 {
		return nil, fmt.Errorf("chave de cifra com %d bytes, precisa de 32", len(chave))
	}
	bloco, err := aes.NewCipher(chave)
	if err != nil {
		return nil, fmt.Errorf("criar cifra: %w", err)
	}
	aead, err := cipher.NewGCM(bloco)
	if err != nil {
		return nil, fmt.Errorf("criar GCM: %w", err)
	}
	return &Cifra{aead: aead}, nil
}

// Cifrar devolve nonce seguido do texto cifrado; associado (o tenant) prende o cifrado ao dono.
func (c *Cifra) Cifrar(texto, associado []byte) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("gerar nonce: %w", err)
	}
	return c.aead.Seal(nonce, nonce, texto, associado), nil
}

// Decifrar falha se o dado foi alterado, cifrado com outra chave ou com outro dado associado.
func (c *Cifra) Decifrar(dado, associado []byte) ([]byte, error) {
	n := c.aead.NonceSize()
	if len(dado) < n {
		return nil, errors.New("dado cifrado curto demais")
	}
	texto, err := c.aead.Open(nil, dado[:n], dado[n:], associado)
	if err != nil {
		return nil, fmt.Errorf("decifrar: %w", err)
	}
	return texto, nil
}
