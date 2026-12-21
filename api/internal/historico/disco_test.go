package historico

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/cifra"
)

func cifraDeTeste(t *testing.T) *cifra.Cifra {
	t.Helper()
	chave := make([]byte, 32)
	_, _ = rand.Read(chave)
	c, err := cifra.New(base64.StdEncoding.EncodeToString(chave))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestOriginalCifradoEmDisco(t *testing.T) {
	dir := t.TempDir()
	m := &Modulo{cifra: cifraDeTeste(t), midiaDir: dir}
	dados := arquivoSintetico()
	if err := m.gravarOriginal("tenant-a", "foto-1", dados); err != nil {
		t.Fatal(err)
	}
	caminho := filepath.Join(dir, "tenant-a", "historico-original", "foto-1")
	gravado, err := os.ReadFile(caminho) //nolint:gosec // caminho dentro do TempDir do teste
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(gravado, []byte(senhaFalsa)) || bytes.Contains(gravado, []byte("clickup_id")) {
		t.Fatal("original gravado em claro")
	}
	info, _ := os.Stat(caminho)
	pasta, _ := os.Stat(filepath.Dir(caminho))
	if info.Mode().Perm() != 0o600 || pasta.Mode().Perm() != 0o700 {
		t.Errorf("permissões %v %v", info.Mode().Perm(), pasta.Mode().Perm())
	}
	lido, err := m.lerOriginal("tenant-a", "foto-1")
	if err != nil || !bytes.Equal(lido, dados) {
		t.Fatalf("decifrar: %v", err)
	}
	// Trocado de lugar (outro tenant ou fotografia), o dado associado não bate.
	_ = os.MkdirAll(filepath.Join(dir, "tenant-b", "historico-original"), 0o700)
	_ = os.WriteFile(filepath.Join(dir, "tenant-b", "historico-original", "foto-1"), gravado, 0o600) //nolint:gosec // TempDir do teste
	if _, err := m.lerOriginal("tenant-b", "foto-1"); err == nil {
		t.Error("original de outro tenant decifrou")
	}
	if err := m.gravarOriginal("tenant-a", "foto-1", dados); err != nil {
		t.Errorf("regravar: %v", err)
	}
	m.apagarOriginal("tenant-a", "foto-1")
	if _, err := os.Stat(caminho); !os.IsNotExist(err) {
		t.Error("apagarOriginal não apagou")
	}
}
