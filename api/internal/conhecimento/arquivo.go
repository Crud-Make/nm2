package conhecimento

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Limites do upload (contrato, x-limites de enviarFonteConhecimento; spec 022, cenários 3 a 6).
const (
	arquivoMaximo = 200 << 20
	prazoPDF      = 60 * time.Second
)

// Tipos aceitos, decididos pelos bytes, nunca pela extensão.
const (
	tipoPDF   = "pdf"
	tipoTexto = "texto"
	// tipoOffice é Word, Excel ou OpenDocument: o texto sai do XML de dentro do zip.
	tipoOffice = "office"
	// tipoOutro é o arquivo que não dá para ler: fica guardado como sem_texto, sem recusa.
	tipoOutro = "outro"
	// tipoVideo não vai para a transcrição: fica sem_texto pedindo o áudio.
	tipoVideo = "video"
)

// motivoVideo é o que a tela mostra no vídeo guardado.
const motivoVideo = "Vídeo não é lido; envie o áudio."

// ehVideo reconhece MP4/MOV de vídeo pela marca do ftyp; M4A/M4B/M4P/F4A são áudio.
func ehVideo(dados []byte) bool {
	if len(dados) < 12 || string(dados[4:8]) != "ftyp" {
		return false
	}
	switch string(dados[8:12]) {
	case "M4A ", "M4B ", "M4P ", "F4A ":
		return false
	}
	return true
}

// recusaArquivo é o 422 com a frase que a tela mostra.
type recusaArquivo struct{ detalhe string }

func (r *recusaArquivo) Error() string { return "arquivo recusado: " + r.detalhe }

// errSemTexto é o PDF só de imagem: sem OCR na 1ª versão (spec 022, cenário 4).
var errSemTexto = errors.New("pdf sem texto")

// motivoSemTexto é o que a tela mostra na fonte sem_texto.
const motivoSemTexto = "Arquivo guardado, mas sem texto para ler (PDF digitalizado ou formato que não dá para ler). Envie a versão em PDF com texto ou TXT para o acervo responder por ele."

// tipoDoArquivo aceita PDF, texto (MD, TXT, CSV, HTML, RTF em UTF-8), docx, xlsx, pptx, odt, foto e áudio; o resto
// entra como tipoOutro (guardado sem texto). Só o arquivo vazio é recusado.
func tipoDoArquivo(dados []byte) (string, error) {
	switch {
	case len(bytes.TrimSpace(dados)) == 0:
		return "", &recusaArquivo{detalhe: "O arquivo está vazio."}
	case bytes.HasPrefix(dados, []byte("%PDF-")):
		return tipoPDF, nil
	case bytes.HasPrefix(dados, []byte("PK\x03\x04")) && partesOffice(dados) != nil:
		return tipoOffice, nil
	case ehVideo(dados):
		return tipoVideo, nil
	case mimeDaMidiaTipo(dados) != "":
		return mimeDaMidiaTipo(dados), nil
	case utf8.Valid(dados) && !bytes.ContainsRune(dados, 0):
		return tipoTexto, nil
	}
	return tipoOutro, nil
}

// partesOffice devolve as partes do zip que têm o texto do Word, do Excel ou do OpenDocument; nil se não é nenhum.
func partesOffice(dados []byte) []*zip.File {
	z, err := zip.NewReader(bytes.NewReader(dados), int64(len(dados)))
	if err != nil {
		return nil
	}
	var partes []*zip.File
	for _, f := range z.File {
		if f.Name == "word/document.xml" || f.Name == "xl/sharedStrings.xml" || f.Name == "content.xml" ||
			strings.HasPrefix(f.Name, "xl/worksheets/sheet") || strings.HasPrefix(f.Name, "ppt/slides/slide") ||
			strings.HasPrefix(f.Name, "ppt/notesSlides/notesSlide") {
			partes = append(partes, f)
		}
	}
	// Slides na ordem do número (slide2 antes de slide10), não na do zip; anotações depois dos slides.
	slices.SortStableFunc(partes, func(a, b *zip.File) int { return numeroSlide(a.Name) - numeroSlide(b.Name) })
	return partes
}

// numeroSlide é o N de ppt/slides/slideN.xml (1e6+N nas anotações); 0 para as outras partes.
func numeroSlide(nome string) int {
	if n, ok := strings.CutPrefix(nome, "ppt/notesSlides/notesSlide"); ok {
		i, _ := strconv.Atoi(strings.TrimSuffix(n, ".xml"))
		return 1_000_000 + i
	}
	n, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(nome, "ppt/slides/slide"), ".xml"))
	return n
}

// lerOffice junta o texto de dentro das tags XML das partes, um parágrafo por elemento.
func lerOffice(dados []byte) (string, error) {
	var b strings.Builder
	for _, f := range partesOffice(dados) {
		r, err := f.Open()
		if err != nil {
			return "", fmt.Errorf("abrir %s: %w", f.Name, err)
		}
		d := xml.NewDecoder(r)
		for {
			t, err := d.Token()
			if err != nil {
				break // fim da parte ou XML quebrado: fica o que já saiu
			}
			switch v := t.(type) {
			case xml.CharData:
				b.Write(v)
			case xml.EndElement:
				if v.Name.Local == "p" || v.Name.Local == "si" || v.Name.Local == "c" || v.Name.Local == "row" {
					b.WriteByte('\n')
				}
			}
		}
		_ = r.Close()
	}
	return b.String(), nil
}

// extrairTexto devolve o texto do arquivo guardado; o PDF passa pelo pdftotext com prazo de 60 s.
func extrairTexto(ctx context.Context, dados []byte, prazo time.Duration) (string, error) {
	tipo, err := tipoDoArquivo(dados)
	if err != nil {
		return "", err
	}
	texto := string(dados)
	switch tipo {
	case tipoOutro:
		return "", errSemTexto
	case tipoVideo:
		return "", &semTextoPorque{detalhe: motivoVideo}
	case tipoPDF:
		texto, err = lerPDF(ctx, dados, prazo)
	case tipoOffice:
		texto, err = lerOffice(dados)
	}
	if err != nil {
		return "", err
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

// TextoDe é o texto que a base tira do arquivo (PDF, texto, Word, Excel, OpenDocument); erro quando não há texto.
func TextoDe(ctx context.Context, dados []byte) (string, error) {
	return extrairTexto(ctx, dados, prazoPDF)
}
