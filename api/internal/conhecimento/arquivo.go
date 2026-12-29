package conhecimento

import (
	"archive/zip"
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/midia"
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

// emMemoria deixa o arquivo pequeno, já carregado, ser lido como o do disco.
func emMemoria(dados []byte) *io.SectionReader {
	return io.NewSectionReader(bytes.NewReader(dados), 0, int64(len(dados)))
}

// cabecaDe são os primeiros bytes, que bastam para reconhecer o tipo (http.DetectContentType olha até 512).
func cabecaDe(c *io.SectionReader) []byte {
	b := make([]byte, 512)
	n, _ := c.ReadAt(b, 0) // arquivo menor volta inteiro, com io.EOF
	return b[:n]
}

// todas diz se toda runa do arquivo passa em vale, lendo aos pedaços; byte que não é UTF-8 reprova.
func todas(c *io.SectionReader, vale func(rune) bool) bool {
	r := bufio.NewReader(io.NewSectionReader(c, 0, c.Size()))
	for {
		runa, n, err := r.ReadRune()
		if err != nil {
			return errors.Is(err, io.EOF)
		}
		if runa == utf8.RuneError && n == 1 || !vale(runa) {
			return false
		}
	}
}

// conferirVazio recusa o arquivo sem nada além de espaço: o único que a base não guarda.
func conferirVazio(c *io.SectionReader) error {
	if todas(c, unicode.IsSpace) {
		return &recusaArquivo{detalhe: "O arquivo está vazio."}
	}
	return nil
}

// tipoDoArquivo aceita PDF, texto (MD, TXT, CSV, HTML, RTF em UTF-8), docx, xlsx, pptx, odt, foto e áudio; o resto
// entra como tipoOutro (guardado sem texto). Só o arquivo vazio é recusado.
func tipoDoArquivo(c *io.SectionReader) (string, error) {
	if err := conferirVazio(c); err != nil {
		return "", err
	}
	cabeca := cabecaDe(c)
	switch {
	case bytes.HasPrefix(cabeca, []byte("%PDF-")):
		return tipoPDF, nil
	case bytes.HasPrefix(cabeca, []byte("PK\x03\x04")) && partesOffice(c) != nil:
		return tipoOffice, nil
	case ehVideo(cabeca):
		return tipoVideo, nil
	case mimeDaMidiaTipo(cabeca) != "":
		return mimeDaMidiaTipo(cabeca), nil
	case todas(c, func(r rune) bool { return r != 0 }):
		return tipoTexto, nil
	}
	return tipoOutro, nil
}

// partesOffice devolve as partes do zip que têm o texto do Word, do Excel ou do OpenDocument; nil se não é nenhum.
func partesOffice(c *io.SectionReader) []*zip.File {
	z, err := zip.NewReader(c, c.Size())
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

// lerOffice junta o texto de dentro das tags XML das partes, um parágrafo por elemento; a planilha sai linha a linha
// (lerFolha).
func lerOffice(c *io.SectionReader) (string, error) {
	var b strings.Builder
	partes := partesOffice(c)
	textos, err := textosDaPlanilha(partes)
	if err != nil {
		return "", err
	}
	for _, f := range partes {
		if f.Name == "xl/sharedStrings.xml" {
			continue // já está nas células
		}
		r, err := f.Open()
		if err != nil {
			return "", fmt.Errorf("abrir %s: %w", f.Name, err)
		}
		d := xml.NewDecoder(r)
		if strings.HasPrefix(f.Name, "xl/") {
			err = lerFolha(d, textos, &b)
			_ = r.Close()
			if err != nil {
				return "", err
			}
			continue
		}
		for {
			t, err := d.Token()
			if err != nil {
				break // fim da parte ou XML quebrado: fica o que já saiu
			}
			if b.Len() > textoMaximo {
				_ = r.Close()
				return "", errTextoGrande
			}
			switch v := t.(type) {
			case xml.StartElement:
				if v.Name.Local == "spreadsheet" { // planilha do OpenDocument
					if err := lerFolha(d, nil, &b); err != nil {
						_ = r.Close()
						return "", err
					}
				}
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
func extrairTexto(ctx context.Context, c *io.SectionReader, prazo time.Duration) (string, error) {
	tipo, err := tipoDoArquivo(c)
	if err != nil {
		return "", err
	}
	var texto string
	switch tipo {
	case tipoOutro:
		return "", errSemTexto
	case tipoVideo:
		return "", &semTextoPorque{detalhe: motivoVideo}
	case tipoPDF:
		texto, err = lerPDF(ctx, c, prazo)
	case tipoOffice:
		texto, err = lerOffice(c)
	default:
		var dados []byte
		if dados, err = lerAte(c, textoMaximo); errors.Is(err, midia.ErrArquivoGrande) {
			err = errTextoGrande
		}
		texto = string(dados)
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

// textoMaximo é o maior texto que a base tira de um arquivo: a indexação segura o texto e os vetores dele na memória.
const textoMaximo = 20 << 20

// errTextoGrande deixa a fonte sem_texto com o motivo, como o PDF digitalizado grande demais.
var errTextoGrande = &semTextoPorque{detalhe: "Arquivo guardado, mas o texto dele passa de 20 MB. Divida o arquivo e envie as partes."}

// saidaLimitada guarda o texto que o pdftotext escreve e para em textoMaximo.
type saidaLimitada struct {
	bytes.Buffer
	estourou bool
}

func (s *saidaLimitada) Write(p []byte) (int, error) {
	if s.Len()+len(p) > textoMaximo {
		s.estourou = true
		return 0, errTextoGrande
	}
	return s.Buffer.Write(p)
}

// noDisco devolve o caminho do conteúdo que vem de um arquivo, para o poppler ler de lá; vazio se está na memória.
func noDisco(c *io.SectionReader) string {
	origem, _, _ := c.Outer()
	if f, ok := origem.(*os.File); ok {
		return f.Name()
	}
	return ""
}

// lerPDF lê o texto e, nas páginas com tabela, troca pela leitura -layout, que mantém o nome e o valor na mesma linha.
func lerPDF(ctx context.Context, c *io.SectionReader, prazo time.Duration) (string, error) {
	texto, err := pdftotext(ctx, c, prazo)
	if err != nil || strings.TrimSpace(texto) == "" {
		return texto, err
	}
	layout, err := pdftotext(ctx, c, prazo, "-layout")
	if err != nil && ctx.Err() != nil {
		return "", err
	}
	if err != nil { // o texto já saiu: a falha da segunda leitura não perde o arquivo
		slog.WarnContext(ctx, "conhecimento.pdf_layout", "erro", err)
		return texto, nil
	}
	return comTabelas(texto, layout), nil
}

// pdftotext roda o programa do poppler (já na imagem da API e no CI, como no MinutoNM); pela entrada padrão, o poppler
// guardaria o arquivo inteiro na memória dele, então o que está no disco vai pelo caminho.
func pdftotext(ctx context.Context, c *io.SectionReader, prazo time.Duration, opcoes ...string) (string, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazo)
	defer cancelar()
	var saida saidaLimitada
	entrada := cmp.Or(noDisco(c), "-")
	cmd := exec.CommandContext(ctx, "pdftotext", append(opcoes, "-enc", "UTF-8", entrada, "-")...) //nolint:gosec // caminho do nosso disco
	cmd.Stdout = &saida
	if entrada == "-" {
		cmd.Stdin = io.NewSectionReader(c, 0, c.Size())
	}
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", fmt.Errorf("%w: pdftotext passou de %s", errPDFTravou, prazo)
	}
	if saida.estourou {
		return "", errTextoGrande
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
	return TextoDoConteudo(ctx, emMemoria(dados))
}

// TextoDoConteudo é o TextoDe do arquivo que está no disco, sem carregá-lo inteiro.
func TextoDoConteudo(ctx context.Context, c *io.SectionReader) (string, error) {
	return extrairTexto(ctx, c, prazoPDF)
}
