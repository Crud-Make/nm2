package usuario

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"

	"golang.org/x/crypto/argon2"
)

// Mínimos da OWASP para argon2id; ficam gravados no hash para poder subir sem invalidar senhas.
const (
	memoriaKiB  = 19 * 1024
	iteracoes   = 2
	paralelismo = 1
	tamanhoSal  = 16
	tamanhoHash = 32
)

var b64 = base64.RawStdEncoding

// hashFalso roda contra e-mail inexistente, para o tempo do login não revelar se a conta existe.
var hashFalso = sync.OnceValue(func() string { return gerarHash(rand.Text()) })

// gerarHash devolve o formato PHC: $argon2id$v=19$m=...,t=...,p=...$sal$hash.
func gerarHash(senha string) string {
	sal := make([]byte, tamanhoSal)
	_, _ = rand.Read(sal) // crypto/rand nunca devolve erro: falhando, derruba o processo

	chave := argon2.IDKey([]byte(senha), sal, iteracoes, memoriaKiB, paralelismo, tamanhoHash)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memoriaKiB, iteracoes, paralelismo, b64.EncodeToString(sal), b64.EncodeToString(chave))
}

// conferir lê os parâmetros do próprio hash e compara em tempo constante.
func conferir(hash, senha string) (bool, error) {
	partes := strings.Split(hash, "$")
	if len(partes) != 6 || partes[1] != "argon2id" {
		return false, errors.New("hash de senha fora do formato PHC")
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(partes[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false, fmt.Errorf("ler parâmetros do hash: %w", err)
	}
	sal, err := b64.DecodeString(partes[4])
	if err != nil {
		return false, fmt.Errorf("ler sal: %w", err)
	}
	esperado, err := b64.DecodeString(partes[5])
	if err != nil {
		return false, fmt.Errorf("ler hash: %w", err)
	}
	obtido := argon2.IDKey([]byte(senha), sal, t, m, p, uint32(len(esperado))) //nolint:gosec // len de 32 bytes cabe em uint32
	return subtle.ConstantTimeCompare(esperado, obtido) == 1, nil
}
