package cifra

import (
	"bytes"
	"encoding/base64"
	"testing"
)

var chave = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))

func TestCifrarEDecifrar(t *testing.T) {
	c, err := New(chave)
	if err != nil {
		t.Fatal(err)
	}
	cifrado, err := c.Cifrar([]byte("token secreto"), []byte("tenant-a"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(cifrado, []byte("token secreto")) {
		t.Fatal("o texto aparece em claro no cifrado")
	}
	texto, err := c.Decifrar(cifrado, []byte("tenant-a"))
	if err != nil {
		t.Fatal(err)
	}
	if string(texto) != "token secreto" {
		t.Errorf("Decifrar = %q, quero %q", texto, "token secreto")
	}
}

func TestDecifrar_AlteradoFalha(t *testing.T) {
	c, err := New(chave)
	if err != nil {
		t.Fatal(err)
	}
	cifrado, err := c.Cifrar([]byte("token"), []byte("tenant-a"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Decifrar(cifrado, []byte("tenant-b")); err == nil {
		t.Error("Decifrar com o tenant de outro = nil, quero erro")
	}
	cifrado[len(cifrado)-1] ^= 1
	if _, err := c.Decifrar(cifrado, []byte("tenant-a")); err == nil {
		t.Error("Decifrar de dado alterado = nil, quero erro")
	}
	if _, err := c.Decifrar([]byte{1, 2}, nil); err == nil {
		t.Error("Decifrar de dado curto = nil, quero erro")
	}
}

func TestNew_ChaveInvalida(t *testing.T) {
	for nome, valor := range map[string]string{
		"vazia":      "",
		"não base64": "%%%",
		"16 bytes":   base64.StdEncoding.EncodeToString(make([]byte, 16)),
	} {
		if _, err := New(valor); err == nil {
			t.Errorf("New(%s) = nil, quero erro", nome)
		}
	}
}
