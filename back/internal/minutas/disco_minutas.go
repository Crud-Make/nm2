package minutas

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
)

// discoMinutas grava em <MIDIA_DIR>/<tenant>/minutas/<arquivo_id>; os.Root impede que um nome escape do diretório.
type discoMinutas struct {
	raiz *os.Root
}

// temporario é o arquivo já no disco com nome provisório, à espera do id que o banco dá.
type temporario struct {
	pasta   string
	nome    string
	tamanho int64
	soma    string // sha256 em hexadecimal
}

// gravar escreve num temporário; fixar dá o nome final, para quem lê nunca ver arquivo pela metade.
func (d *discoMinutas) gravar(tenant string, conteudo io.Reader) (temporario, error) {
	t := temporario{pasta: path.Join(tenant, "minutas"), nome: ".parcial-" + rand.Text()}
	if err := d.raiz.MkdirAll(t.pasta, 0o700); err != nil {
		return temporario{}, fmt.Errorf("criar pasta das minutas: %w", err)
	}
	f, err := d.raiz.OpenFile(path.Join(t.pasta, t.nome), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return temporario{}, fmt.Errorf("criar arquivo: %w", err)
	}
	soma := sha256.New()
	t.tamanho, err = io.Copy(io.MultiWriter(f, soma), conteudo)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		d.descartar(t)
		return temporario{}, fmt.Errorf("gravar arquivo: %w", err)
	}
	t.soma = hex.EncodeToString(soma.Sum(nil))
	return t, nil
}

// fixar renomeia o temporário para o id; o timbrado trocado sobrescreve o antigo de uma vez.
func (d *discoMinutas) fixar(t temporario, id string) error {
	if err := d.raiz.Rename(path.Join(t.pasta, t.nome), path.Join(t.pasta, id)); err != nil {
		return fmt.Errorf("fixar arquivo: %w", err)
	}
	return nil
}

// descartar apaga o temporário que não vai virar arquivo (repetido ou recusado).
func (d *discoMinutas) descartar(t temporario) {
	_ = d.raiz.Remove(path.Join(t.pasta, t.nome)) // já pode não existir; nada a fazer se falhar
}

// abrir devolve o arquivo para leitura; quem chama fecha.
func (d *discoMinutas) abrir(tenant, id string) (*os.File, error) {
	f, err := d.raiz.Open(path.Join(tenant, "minutas", id))
	if err != nil {
		return nil, fmt.Errorf("abrir arquivo: %w", err)
	}
	return f, nil
}

// existe diz se o arquivo final já está no disco (upload repetido).
func (d *discoMinutas) existe(tenant, id string) bool {
	_, err := d.raiz.Stat(path.Join(tenant, "minutas", id))
	return err == nil
}

// caminho é o caminho absoluto, para os binários do poppler e do tesseract.
func (d *discoMinutas) caminho(tenant, id string) string {
	return filepath.Join(d.raiz.Name(), tenant, "minutas", id)
}

// apagar tira o arquivo final do disco; o que já não existe não é erro (apagar de novo).
func (d *discoMinutas) apagar(tenant, id string) error {
	err := d.raiz.Remove(path.Join(tenant, "minutas", id))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("apagar arquivo: %w", err)
	}
	return nil
}
