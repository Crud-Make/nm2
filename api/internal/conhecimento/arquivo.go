package conhecimento

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"
)

// Limites do upload (contrato, x-limites de enviarFonteConhecimento; spec 022, cenários 3 a 6).
const (
	arquivoMaximo = 20 << 20
	prazoPDF      = 60 * time.Second
)

// Tipos aceitos, decididos pelos bytes, nunca pela extensão.
const (
	tipoPDF   = "pdf"
	tipoTexto = "texto"
)

// recusaArquivo é o 422 com a frase que a tela mostra.
type recusaArquivo struct{ detalhe string }

func (r *recusaArquivo) Error() string { return "arquivo recusado: " + r.detalhe }

// errSemTexto é o PDF só de imagem: sem OCR na 1ª versão (spec 022, cenário 4).
var errSemTexto = errors.New("pdf sem texto")

// motivoSemTexto é o que a tela mostra na fonte sem_texto.
const motivoSemTexto = "O PDF não tem texto selecionável (parece digitalizado). Envie a versão com texto selecionável."

// tipoDoArquivo aceita PDF, texto (MD ou TXT em UTF-8), foto e áudio; .docx e .xlsx ensinam a salvar em PDF ou TXT.
func tipoDoArquivo(dados []byte) (string, error) {
	switch {
	case bytes.HasPrefix(dados, []byte("%PDF-")):
		return tipoPDF, nil
	case bytes.HasPrefix(dados, []byte("PK\x03\x04")):
		if office := escritorio(dados); office != "" {
			return "", &recusaArquivo{detalhe: "Arquivo " + office + " não é aceito. No Word ou no Excel, use Salvar como e escolha PDF ou TXT."}
		}
	case mimeDaMidiaTipo(dados) != "":
		return mimeDaMidiaTipo(dados), nil
	case utf8.Valid(dados) && !bytes.ContainsRune(dados, 0) && len(bytes.TrimSpace(dados)) > 0:
		return tipoTexto, nil
	}
	return "", &recusaArquivo{detalhe: "Envie PDF, MD, TXT, foto ou áudio."}
}

// escritorio reconhece o zip do Word e do Excel pela parte principal.
func escritorio(dados []byte) string {
	z, err := zip.NewReader(bytes.NewReader(dados), int64(len(dados)))
	if err != nil {
		return ""
	}
	for _, f := range z.File {
		switch f.Name {
		case "word/document.xml":
			return ".docx"
		case "xl/workbook.xml":
			return ".xlsx"
		}
	}
	return ""
}

// extrairTexto devolve o texto do arquivo guardado; o PDF passa pelo pdftotext com prazo de 60 s.
func extrairTexto(ctx context.Context, dados []byte, prazo time.Duration) (string, error) {
	tipo, err := tipoDoArquivo(dados)
	if err != nil {
		return "", err
	}
	texto := string(dados)
	if tipo == tipoPDF {
		if texto, err = lerPDF(ctx, dados, prazo); err != nil {
			return "", err
		}
	}
	// O Postgres não aceita NUL nem UTF-8 inválido em text.
	texto = strings.ToValidUTF8(strings.ReplaceAll(texto, "\x00", ""), "")
	if strings.TrimSpace(strings.ReplaceAll(texto, "\f", "")) == "" {
		return "", errSemTexto
	}
	return texto, nil
}

// lerPDF roda o pdftotext do poppler (já na imagem da API e no CI, como no MinutoNM) lendo da entrada padrão.
func lerPDF(ctx context.Context, dados []byte, prazo time.Duration) (string, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazo)
	defer cancelar()
	var saida, saidaErro bytes.Buffer
	cmd := exec.CommandContext(ctx, "pdftotext", "-enc", "UTF-8", "-", "-")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(dados), &saida, &saidaErro
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", fmt.Errorf("%w: pdftotext passou de %s", errPDFTravou, prazo)
	}
	if _, saiu := errors.AsType[*exec.ExitError](err); saiu {
		return "", &recusaArquivo{detalhe: "PDF corrompido, protegido por senha ou ilegível."}
	}
	if err != nil {
		return "", fmt.Errorf("pdftotext: %w", err)
	}
	return saida.String(), nil
}

// errPDFTravou é a extração que passou do prazo: a fonte fica falhou (spec 022, cenário 6).
var errPDFTravou = errors.New("extração do pdf travou")
