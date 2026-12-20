package conhecimento

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"

	"github.com/jackc/pgx/v5/pgtype"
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

// gravar escreve num nome provisório e renomeia, para o job nunca ler arquivo pela metade.
func (d *disco) gravar(tenant, fonte string, dados []byte) error {
	pasta := path.Join(tenant, "conhecimento")
	if err := d.raiz.MkdirAll(pasta, 0o700); err != nil {
		return fmt.Errorf("criar pasta do conhecimento: %w", err)
	}
	parcial := path.Join(pasta, ".parcial-"+fonte)
	f, err := d.raiz.OpenFile(parcial, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("criar arquivo: %w", err)
	}
	_, err = f.Write(dados)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		_ = d.raiz.Remove(parcial) // falhou ao gravar; o resto não importa
		return fmt.Errorf("gravar arquivo: %w", err)
	}
	if err := d.raiz.Rename(parcial, caminhoArquivo(tenant, fonte)); err != nil {
		return fmt.Errorf("fixar arquivo: %w", err)
	}
	return nil
}

// ler devolve o arquivo inteiro; o upload já limitou a 200 MB.
func (d *disco) ler(tenant, fonte string) ([]byte, error) {
	f, err := d.raiz.Open(caminhoArquivo(tenant, fonte))
	if err != nil {
		return nil, fmt.Errorf("abrir arquivo da fonte: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	dados, err := io.ReadAll(io.LimitReader(f, arquivoMaximo+1))
	if err != nil {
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
