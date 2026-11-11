package minutas

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image/color"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// Extração da spec 019 (item 2) e da decisão 011: PDF com texto, PDF digitalizado (OCR), ilegível e .docx.

// precisa pula só fora do CI; no CI o poppler e o tesseract estão instalados e o teste tem de rodar.
func precisa(t *testing.T, binarios ...string) {
	t.Helper()
	for _, b := range binarios {
		if _, err := exec.LookPath(b); err != nil {
			if os.Getenv("CI") != "" {
				t.Fatalf("%s ausente no CI", b)
			}
			t.Skipf("%s ausente: o teste roda no CI", b)
		}
	}
}

// montarPDF escreve um PDF de uma página com o conteúdo e os recursos dados, xref correto.
func montarPDF(conteudo, recursos string, extra ...string) []byte {
	objs := append([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources " + recursos + " >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(conteudo), conteudo),
	}, extra...)
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.Bytes()
}

func pdfComTexto(texto string) []byte {
	return montarPDF("BT /F1 28 Tf 72 700 Td ("+texto+") Tj ET", "<< /Font << /F1 5 0 R >> >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
}

// pdfDigitalizado renderiza o PDF de texto em JPEG e embrulha a imagem num PDF sem texto, como um scanner.
func pdfDigitalizado(t *testing.T, dir, texto string) []byte {
	t.Helper()
	origem := gravar(t, dir, "origem.pdf", pdfComTexto(texto))
	prefixo := filepath.Join(dir, "pagina")
	if out, err := exec.CommandContext(t.Context(), "pdftoppm", "-r", "150", "-gray", "-jpeg", "-singlefile", origem, prefixo).CombinedOutput(); err != nil { //nolint:gosec // caminhos do t.TempDir
		t.Fatalf("pdftoppm: %v %s", err, out)
	}
	img, err := os.ReadFile(prefixo + ".jpg") //nolint:gosec // arquivo do t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(img))
	if err != nil {
		t.Fatal(err)
	}
	cores := "/DeviceRGB"
	if cfg.ColorModel == color.GrayModel {
		cores = "/DeviceGray"
	}
	imagem := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace %s /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n%s\nendstream",
		cfg.Width, cfg.Height, cores, len(img), img)
	return montarPDF("q 612 0 0 792 0 0 cm /Im1 Do Q", "<< /XObject << /Im1 5 0 R >> >>", imagem)
}

func gravar(t *testing.T, dir, nome string, dados []byte) string {
	t.Helper()
	caminho := filepath.Join(dir, nome)
	if err := os.WriteFile(caminho, dados, 0o600); err != nil {
		t.Fatal(err)
	}
	return caminho
}

func TestLerPDF_ComTexto(t *testing.T) {
	precisa(t, "pdfinfo", "pdftotext")
	r, err := lerPDF(t.Context(), gravar(t, t.TempDir(), "a.pdf", pdfComTexto("PETICAO INICIAL DE COBRANCA")))
	if err != nil {
		t.Fatal(err)
	}
	if r.estado != arqPronto || r.paginas != 1 || !strings.Contains(r.texto, "PETICAO INICIAL") {
		t.Fatalf("quero pronto, 1 página e o texto; veio %+v", r)
	}
}

func TestLerPDF_DigitalizadoPassaPeloOCR(t *testing.T) {
	precisa(t, "pdfinfo", "pdftotext", "pdftoppm", "tesseract")
	dir := t.TempDir()
	r, err := lerPDF(t.Context(), gravar(t, dir, "scan.pdf", pdfDigitalizado(t, dir, "PETICAO INICIAL DE COBRANCA")))
	if err != nil {
		t.Fatal(err)
	}
	if r.estado != arqPronto || !strings.Contains(strings.ToUpper(r.texto), "COBRANCA") {
		t.Fatalf("quero o texto lido pelo OCR; veio %+v", r)
	}
}

func TestLerPDF_CorrompidoFicaIlegivel(t *testing.T) {
	precisa(t, "pdfinfo")
	r, err := lerPDF(t.Context(), gravar(t, t.TempDir(), "x.pdf", []byte("%PDF-1.4\nlixo")))
	if err != nil {
		t.Fatal(err)
	}
	if r.estado != arqIlegivel || r.motivo == "" {
		t.Fatalf("quero ilegivel com motivo; veio %+v", r)
	}
}

// pdfDePaginas monta um PDF com n páginas em branco, para o teto de páginas.
func pdfDePaginas(n int) []byte {
	objs := make([]string, 0, n+2)
	kids := make([]string, n)
	for i := range n {
		kids[i] = fmt.Sprintf("%d 0 R", i+3)
	}
	objs = append(objs, "<< /Type /Catalog /Pages 2 0 R >>",
		fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), n))
	for range n {
		objs = append(objs, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] >>")
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.Bytes()
}

func TestLerPDF_AcimaDoLimiteFicaGrandeDemais(t *testing.T) {
	precisa(t, "pdfinfo")
	r, err := lerPDF(t.Context(), gravar(t, t.TempDir(), "g.pdf", pdfDePaginas(paginasMaximo+1)))
	if err != nil {
		t.Fatal(err)
	}
	if r.estado != arqGrande || r.paginas != paginasMaximo+1 || r.texto != "" {
		t.Fatalf("quero grande_demais sem texto; veio %+v", r)
	}
}

// Sem o poppler no PATH: não repete, marca ilegível com o motivo e abre um só aviso crítico.
func TestExtrairSemLeitorAvisaENaoRepete(t *testing.T) {
	e := novoAmbiente(t)
	doc := e.documento(t, e.a, arqExtraindo, "")
	t.Setenv("PATH", t.TempDir())
	job := &river.Job[ExtrairArgs]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 5},
		Args: ExtrairArgs{TenantID: e.a.tenant.String(), ArquivoID: doc.String()}}
	if err := NovoExtrator(e.m.arquivos).Work(t.Context(), job); err != nil {
		t.Fatalf("quero o job encerrado sem nova tentativa; veio %v", err)
	}
	var estado, motivo string
	if err := e.pool.QueryRow(t.Context(), "SELECT estado, motivo FROM arquivos_minuta WHERE id = $1", doc).Scan(&estado, &motivo); err != nil {
		t.Fatal(err)
	}
	if estado != arqIlegivel || motivo != motivoSemLeitor {
		t.Errorf("arquivo = %s %q", estado, motivo)
	}
	if n := e.contar(t, "SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'ocr_indisponivel' AND gravidade = 'critico'", e.a.tenant); n != 1 {
		t.Errorf("avisos = %d, quero 1", n)
	}
}

// docxDeTeste monta o mínimo de um .docx: o zip com word/document.xml.
func docxDeTeste(t *testing.T, xml string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, err := z.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(xml)); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

const documentoXML = `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
	`<w:p><w:r><w:t>DOS FATOS</w:t></w:r></w:p><w:p><w:r><w:t>O autor</w:t><w:tab/><w:t>pede.</w:t></w:r></w:p></w:body></w:document>`

func TestLerDocx(t *testing.T) {
	r, err := lerDocx(gravar(t, t.TempDir(), "m.docx", docxDeTeste(t, documentoXML)))
	if err != nil {
		t.Fatal(err)
	}
	if r.estado != arqPronto || r.texto != "DOS FATOS\nO autor\tpede.\n" {
		t.Fatalf("texto do docx errado: %+v", r)
	}
}

func TestMimePeloConteudoNaoPelaExtensao(t *testing.T) {
	var zipQualquer bytes.Buffer
	z := zip.NewWriter(&zipQualquer)
	_, _ = z.Create("x.txt")
	_ = z.Close()
	dir := t.TempDir()
	casos := map[string]struct {
		dados []byte
		quero string
	}{
		"peca.docx":    {docxDeTeste(t, documentoXML), mimeDOCX},
		"falso.docx":   {zipQualquer.Bytes(), ""},
		"processo.png": {pdfComTexto("x"), mimePDF},
		"foto.pdf":     {[]byte("\x89PNG\r\n\x1a\n...."), mimePNG},
		"texto.pdf":    {[]byte("só texto"), ""},
	}
	for nome, c := range casos {
		f, err := os.Open(gravar(t, dir, nome, c.dados))
		if err != nil {
			t.Fatal(err)
		}
		if got := mimeDoArquivo(f, int64(len(c.dados))); got != c.quero {
			t.Errorf("%s: mime %q, quero %q", nome, got, c.quero)
		}
		_ = f.Close()
	}
}
