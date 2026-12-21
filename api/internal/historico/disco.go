package historico

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
)

// maxArquivo é o corpo-max da carga no contrato (32 MB).
const maxArquivo = 32 << 20

// caminhoOriginal é onde o original cifrado fica, relativo ao MIDIA_DIR (decisão 008). Nenhuma rota lê daqui.
func caminhoOriginal(tenant, fotografia string) string {
	return path.Join(tenant, "historico-original", fotografia)
}

// associadoOriginal prende o cifrado ao escritório, à fotografia e à finalidade: trocado de lugar, não decifra.
func associadoOriginal(tenant, fotografia string) []byte {
	return []byte("historico-original|" + tenant + "|" + fotografia)
}

// gravarOriginal cifra o arquivo e grava num temporário exclusivo, Sync e rename, para nunca existir pela metade.
func (m *Modulo) gravarOriginal(tenant, fotografia string, dados []byte) error {
	cifrado, err := m.cifra.Cifrar(dados, associadoOriginal(tenant, fotografia))
	if err != nil {
		return fmt.Errorf("cifrar original: %w", err)
	}
	raiz, err := os.OpenRoot(m.midiaDir)
	if err != nil {
		return fmt.Errorf("abrir MIDIA_DIR: %w", err)
	}
	defer raiz.Close() //nolint:errcheck // só a raiz; o arquivo é fechado abaixo
	pasta := path.Join(tenant, "historico-original")
	if err := raiz.MkdirAll(pasta, 0o700); err != nil {
		return fmt.Errorf("criar pasta do original: %w", err)
	}
	parcial := path.Join(pasta, ".parcial-"+fotografia)
	f, err := raiz.OpenFile(parcial, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("criar original: %w", err)
	}
	_, err = f.Write(cifrado)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		_ = raiz.Remove(parcial) // falhou ao gravar; o resto não importa
		return fmt.Errorf("gravar original: %w", err)
	}
	if err := raiz.Rename(parcial, caminhoOriginal(tenant, fotografia)); err != nil {
		_ = raiz.Remove(parcial) // o rename falhou; o temporário não serve para nada
		return fmt.Errorf("fixar original: %w", err)
	}
	return nil
}

// lerOriginal decifra o original para reconferir o sha256 (só a carga usa; nenhuma rota).
func (m *Modulo) lerOriginal(tenant, fotografia string) ([]byte, error) {
	raiz, err := os.OpenRoot(m.midiaDir)
	if err != nil {
		return nil, fmt.Errorf("abrir MIDIA_DIR: %w", err)
	}
	defer raiz.Close() //nolint:errcheck // só leitura
	f, err := raiz.Open(caminhoOriginal(tenant, fotografia))
	if err != nil {
		return nil, fmt.Errorf("abrir original: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	cifrado, err := io.ReadAll(io.LimitReader(f, maxArquivo+1024))
	if err != nil {
		return nil, fmt.Errorf("ler original: %w", err)
	}
	return m.cifra.Decifrar(cifrado, associadoOriginal(tenant, fotografia))
}

// apagarOriginal desfaz a gravação quando a transação da carga não confirmou.
func (m *Modulo) apagarOriginal(tenant, fotografia string) {
	raiz, err := os.OpenRoot(m.midiaDir)
	if err != nil {
		return
	}
	defer raiz.Close()                                   //nolint:errcheck // só a raiz
	_ = raiz.Remove(caminhoOriginal(tenant, fotografia)) // já pode não existir
}
