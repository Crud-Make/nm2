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
	"path/filepath"
)

// Parcial é o arquivo já no disco com nome provisório: ninguém segura o conteúdo inteiro na memória (decisão 008).
// Quem o gravou chama Fechar no fim; o que não virou definitivo com Fixar some junto.
type Parcial struct {
	f       *os.File
	raiz    *os.Root
	temp    string // vazio depois de Fixar
	fixo    string // o nome definitivo, para Desfazer
	Tamanho int64
	Soma    string // sha256 em hexadecimal
}

// GravarParcial escreve o conteúdo aos pedaços em <raiz>/<pasta>, já tirando o hash. Acima de maximo, para e devolve
// ErrArquivoGrande; em qualquer falha (disco cheio, envio cancelado) não sobra arquivo.
func GravarParcial(raiz *os.Root, pasta string, conteudo io.Reader, maximo int64) (*Parcial, error) {
	if err := raiz.MkdirAll(pasta, 0o700); err != nil {
		return nil, fmt.Errorf("criar pasta: %w", err)
	}
	temp := path.Join(pasta, ".parcial-"+rand.Text())
	f, err := raiz.OpenFile(temp, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, fmt.Errorf("criar arquivo: %w", err)
	}
	p, soma := &Parcial{f: f, raiz: raiz, temp: temp}, sha256.New()
	p.Tamanho, err = io.Copy(io.MultiWriter(f, soma), io.LimitReader(conteudo, maximo+1))
	if err == nil && p.Tamanho > maximo {
		err = ErrArquivoGrande
	}
	if err == nil {
		err = f.Sync()
	}
	if err != nil {
		p.Fechar()
		return nil, fmt.Errorf("gravar arquivo: %w", err)
	}
	p.Soma = hex.EncodeToString(soma.Sum(nil))
	return p, nil
}

// Conteudo lê o arquivo do começo, direto do disco; cada chamada tem a sua posição.
func (p *Parcial) Conteudo() *io.SectionReader { return io.NewSectionReader(p.f, 0, p.Tamanho) }

// Ler traz o arquivo inteiro para quem só trabalha assim; acima de maximo, ErrArquivoGrande sem carregar nada.
func (p *Parcial) Ler(maximo int64) ([]byte, error) {
	if p.Tamanho > maximo {
		return nil, fmt.Errorf("ler arquivo: %w (%d bytes)", ErrArquivoGrande, maximo)
	}
	dados := make([]byte, p.Tamanho)
	if _, err := io.ReadFull(p.Conteudo(), dados); err != nil {
		return nil, fmt.Errorf("ler arquivo: %w", err)
	}
	return dados, nil
}

// Mime diz o tipo pelos primeiros bytes; o nome só desempata dentro da família (Office).
func (p *Parcial) Mime(nome string) string { return detectar(p.cabeca(), nome) }

func (p *Parcial) cabeca() []byte {
	b := make([]byte, 512)
	n, _ := p.f.ReadAt(b, 0) // arquivo menor que 512 bytes volta inteiro, com io.EOF
	return b[:n]
}

// caminho é o do arquivo ainda provisório, para o programa de fora (ffmpeg) ler do disco.
func (p *Parcial) caminho() string { return filepath.Join(p.raiz.Name(), p.temp) }

// Fixar dá o nome definitivo, dentro da mesma raiz: quem lê nunca vê arquivo pela metade.
func (p *Parcial) Fixar(nome string) error {
	if err := p.raiz.Rename(p.temp, nome); err != nil {
		return fmt.Errorf("fixar arquivo: %w", err)
	}
	p.temp, p.fixo = "", nome
	return nil
}

// Desfazer apaga o arquivo já fixado quando a transação que o ligava a um registro voltou atrás.
func (p *Parcial) Desfazer() {
	if p.fixo != "" {
		_ = p.raiz.Remove(p.fixo) // já pode não existir
	}
}

// Fechar solta o arquivo e apaga o que não foi fixado; repetir, ou chamar sem arquivo, não faz nada.
func (p *Parcial) Fechar() {
	if p == nil {
		return
	}
	_ = p.f.Close() // só leitura daqui em diante
	if p.temp != "" {
		if err := p.raiz.Remove(p.temp); err == nil || errors.Is(err, os.ErrNotExist) {
			p.temp = ""
		}
	}
}
