package midia

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
)

// armazem é a fronteira com o lugar onde o arquivo fica; trocar o disco pelo S3 é trocar esta implementação (decisão 008).
type armazem interface {
	Gravar(tenant string, conteudo io.Reader) (gravado, error)
	Fixar(tenant string, g gravado, id string) error
	Descartar(tenant string, g gravado)
	Abrir(tenant, id string) (*os.File, error)
	Remover(tenant, id string) error
	Pronto() error
}

// disco grava em <dir>/<tenant>/<id>; os.Root impede que um nome escape do diretório.
type disco struct {
	raiz *os.Root
}

// abrirDisco falha na subida se MIDIA_DIR faltar ou não for gravável.
func abrirDisco(dir string) (*disco, error) {
	if dir == "" {
		return nil, errors.New("MIDIA_DIR vazia")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("criar MIDIA_DIR: %w", err)
	}
	raiz, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("abrir MIDIA_DIR: %w", err)
	}
	d := &disco{raiz: raiz}
	if err := d.Pronto(); err != nil {
		return nil, err
	}
	return d, nil
}

// gravado é o arquivo já no disco com nome provisório, à espera do id que o banco dá.
type gravado struct {
	temp    string
	Tamanho int64
	Soma    string // sha256 em hexadecimal
}

// Gravar escreve num temporário; Fixar dá o nome final, para quem lê nunca ver arquivo pela metade.
func (d *disco) Gravar(tenant string, conteudo io.Reader) (gravado, error) {
	if err := d.raiz.MkdirAll(tenant, 0o700); err != nil {
		return gravado{}, fmt.Errorf("criar pasta do tenant: %w", err)
	}
	g := gravado{temp: ".parcial-" + rand.Text()}
	f, err := d.raiz.OpenFile(path.Join(tenant, g.temp), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return gravado{}, fmt.Errorf("criar arquivo: %w", err)
	}
	soma := sha256.New()
	g.Tamanho, err = io.Copy(io.MultiWriter(f, soma), conteudo)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		d.Descartar(tenant, g)
		return gravado{}, fmt.Errorf("gravar arquivo: %w", err)
	}
	g.Soma = hex.EncodeToString(soma.Sum(nil))
	return g, nil
}

// Fixar renomeia o temporário para o id.
func (d *disco) Fixar(tenant string, g gravado, id string) error {
	if err := d.raiz.Rename(path.Join(tenant, g.temp), path.Join(tenant, id)); err != nil {
		return fmt.Errorf("fixar arquivo: %w", err)
	}
	return nil
}

// Descartar apaga o temporário que não vai virar mídia.
func (d *disco) Descartar(tenant string, g gravado) {
	_ = d.raiz.Remove(path.Join(tenant, g.temp)) // já pode não existir; nada a fazer se falhar
}

// Abrir devolve o arquivo para leitura; quem chama fecha.
func (d *disco) Abrir(tenant, id string) (*os.File, error) {
	f, err := d.raiz.Open(path.Join(tenant, id))
	if err != nil {
		return nil, fmt.Errorf("abrir arquivo: %w", err)
	}
	return f, nil
}

// Pronto confere que o diretório aceita escrita, para o /readyz.
func (d *disco) Pronto() error {
	nome := ".pronto-" + rand.Text()
	if err := d.raiz.WriteFile(nome, nil, 0o600); err != nil {
		return fmt.Errorf("MIDIA_DIR não gravável: %w", err)
	}
	if err := d.raiz.Remove(nome); err != nil {
		return fmt.Errorf("MIDIA_DIR: remover teste: %w", err)
	}
	return nil
}
