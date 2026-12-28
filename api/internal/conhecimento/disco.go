package conhecimento

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia"
)

// disco guarda o arquivo enviado em <MIDIA_DIR>/<tenant>/conhecimento/<fonte_id> (decisão 008); o job lê dali.
type disco struct {
	raiz *os.Root
}

func abrirDisco(dir string) (*disco, error) {
	raiz, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("abrir MIDIA_DIR: %w", err)
	}
	return &disco{raiz: raiz}, nil
}

func caminhoArquivo(tenant, fonte string) string { return path.Join(tenant, "conhecimento", fonte) }

// receber grava o que chega aos pedaços, com nome provisório, pela mesma função da mídia; quem chama fecha o Parcial.
func (d *disco) receber(tenant string, conteudo io.Reader) (*midia.Parcial, error) {
	return midia.GravarParcial(d.raiz, path.Join(tenant, "conhecimento"), conteudo, arquivoMaximo)
}

// gravar dá ao arquivo recebido o nome da fonte, sem copiar: o job nunca lê arquivo pela metade.
func (d *disco) gravar(tenant, fonte string, dados *midia.Parcial) error {
	return dados.Fixar(caminhoArquivo(tenant, fonte))
}

// abrir devolve o arquivo da fonte para ler aos pedaços; quem chama fecha o *os.File.
func (d *disco) abrir(tenant, fonte string) (*os.File, *io.SectionReader, error) {
	f, err := d.raiz.Open(caminhoArquivo(tenant, fonte))
	if err != nil {
		return nil, nil, fmt.Errorf("abrir arquivo da fonte: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		return nil, nil, errors.Join(fmt.Errorf("abrir arquivo da fonte: %w", err), f.Close())
	}
	return f, io.NewSectionReader(f, 0, info.Size()), nil
}

// ler devolve o arquivo inteiro, para quem só trabalha assim; o upload já limitou a 200 MB.
func (d *disco) ler(tenant, fonte string) ([]byte, error) {
	f, c, err := d.abrir(tenant, fonte)
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // só leitura
	return lerAte(c, arquivoMaximo)
}

// lerAte traz o conteúdo inteiro, conferindo o tamanho antes; acima de maximo, midia.ErrArquivoGrande.
func lerAte(c *io.SectionReader, maximo int64) ([]byte, error) {
	if c.Size() > maximo {
		return nil, fmt.Errorf("ler arquivo da fonte: %w (%d bytes)", midia.ErrArquivoGrande, maximo)
	}
	dados := make([]byte, c.Size())
	if _, err := c.ReadAt(dados, 0); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("ler arquivo da fonte: %w", err)
	}
	return dados, nil
}

// apagar desfaz a gravação quando a transação da fonte não confirmou.
func (d *disco) apagar(tenant, fonte string) {
	_ = d.raiz.Remove(caminhoArquivo(tenant, fonte)) // já pode não existir
}

// LerArquivo devolve o arquivo original da fonte do tenant (o caminho é por tenant): o aceite do cartão do Caco lê o
// anexo daqui, sem guardar o binário no cartão (spec 092).
func (s *Servico) LerArquivo(tenant pgtype.UUID, fonte string) ([]byte, error) {
	var id pgtype.UUID
	if err := id.Scan(fonte); err != nil {
		return nil, fmt.Errorf("id da fonte: %w", err)
	}
	return s.arquivos.ler(tenant.String(), id.String())
}
