package minutas

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"io"
)

// conferirZip barra a zip bomb pelo tamanho declarado; lerParte corta o que mentir na declaração.
func conferirZip(z *zip.Reader) error {
	var total uint64
	tem := false
	for _, f := range z.File {
		if f.UncompressedSize64 > maxPartePlanilha {
			return errPlanilhaZipGrande
		}
		total += f.UncompressedSize64
		tem = tem || f.Name == parteWorkbook
	}
	if total > maxZipPlanilha {
		return errPlanilhaZipGrande
	}
	if !tem {
		return errPlanilhaTipo
	}
	return nil
}

// abrirParte abre a parte com o teto de 20 MB; a que falta é fs.ErrNotExist.
func abrirParte(z *zip.Reader, nome string) (io.ReadCloser, error) {
	f, err := z.Open(nome)
	if err != nil {
		return nil, err
	}
	return struct {
		io.Reader
		io.Closer
	}{&tetoParte{r: f, resta: maxPartePlanilha}, f}, nil
}

// tetoParte falha quando a parte descompactada passa do teto, em vez de cortar em silêncio.
type tetoParte struct {
	r     io.Reader
	resta int64
}

func (t *tetoParte) Read(p []byte) (int, error) {
	n, err := t.r.Read(p)
	if t.resta -= int64(n); t.resta < 0 {
		return n, errPlanilhaZipGrande
	}
	return n, err
}

// lerXMLParte decodifica a parte inteira; XML quebrado é planilha que não abre.
func lerXMLParte(z *zip.Reader, nome string, destino any) error {
	f, err := abrirParte(z, nome)
	if err != nil {
		return err
	}
	defer f.Close() //nolint:errcheck // só leitura
	if err := xml.NewDecoder(f).Decode(destino); err != nil {
		return erroDeLeitura(err)
	}
	return nil
}

// erroDeLeitura mantém o zip bomb e transforma o resto em planilha que não abre.
func erroDeLeitura(err error) error {
	if errors.Is(err, errPlanilhaZipGrande) {
		return errPlanilhaZipGrande
	}
	return errPlanilhaNaoAbre
}
