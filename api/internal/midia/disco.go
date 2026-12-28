package midia

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
)

// armazem é a fronteira com o lugar onde o arquivo fica; trocar o disco pelo S3 é trocar esta implementação (decisão 008).
type armazem interface {
	Gravar(tenant string, conteudo io.Reader, maximo int64) (*Parcial, error)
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

// Gravar escreve em <dir>/<tenant> com nome provisório; Parcial.Fixar dá o id que o banco devolve.
func (d *disco) Gravar(tenant string, conteudo io.Reader, maximo int64) (*Parcial, error) {
	return GravarParcial(d.raiz, tenant, conteudo, maximo)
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
