package conhecimento

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// pdfVazio é um PDF de uma página sem nenhum texto, como o digitalizado sem OCR.
func pdfVazio() []byte {
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << >> >>",
		"<< /Length 0 >>\nstream\n\nendstream",
	}
	return montarPDF(objs)
}

// montarPDF numera os objetos (o 1 é o catálogo) e escreve o índice.
func montarPDF(objs []string) []byte {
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

// arquivoGuardado grava o arquivo no disco do serviço e devolve a linha da fonte como o job a lê.
func arquivoGuardado(t *testing.T, s *Servico, dados []byte) db.LerFonteRow {
	t.Helper()
	f := db.LerFonteRow{Tipo: tipoDocumento, NomeArquivo: pgtype.Text{String: "a.pdf", Valid: true}}
	if err := f.TenantID.Scan("0199f000-0000-7000-8000-000000000001"); err != nil {
		t.Fatal(err)
	}
	if err := f.ID.Scan("0199f000-0000-7000-8000-000000000002"); err != nil {
		t.Fatal(err)
	}
	p, err := s.arquivos.receber(f.TenantID.String(), bytes.NewReader(dados))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Fechar()
	if err := s.arquivos.gravar(f.TenantID.String(), f.ID.String(), p); err != nil {
		t.Fatal(err)
	}
	return f
}

func servicoComDisco(t *testing.T) *Servico {
	t.Helper()
	s, err := New(nil, &embedderFalso{}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestTrechosDe_PDFSoDeImagemFicaSemTexto(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("pdftotext ausente no CI")
		}
		t.Skip("pdftotext ausente: o teste roda no CI")
	}
	s := servicoComDisco(t)
	_, estado, motivo, err := s.trechosDe(t.Context(), arquivoGuardado(t, s, pdfVazio()))
	if err != nil || estado != estadoSemTexto || !strings.Contains(motivo, "sem texto para ler") {
		t.Fatalf("estado %q motivo %q erro %v", estado, motivo, err)
	}
}

func TestTrechosDe_PDFQueTravaFicaFalhou(t *testing.T) {
	s := servicoComDisco(t)
	s.prazoPDF = 1 // 1 ns: o prazo vence antes do pdftotext responder
	_, estado, motivo, err := s.trechosDe(t.Context(), arquivoGuardado(t, s, pdfVazio()))
	if err != nil || estado != estadoFalhou || !strings.Contains(motivo, "passou de") {
		t.Fatalf("estado %q motivo %q erro %v", estado, motivo, err)
	}
}

func TestEnviar_AcimaDe200MBDa413ComFrase(t *testing.T) {
	s := &Servico{}
	h := servidor.New(nil, "dev", s.Rotas(sessoesFalsas{"adm": {Papel: sessao.Admin}})...)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/conhecimento/fontes/arquivo",
		bytes.NewReader(make([]byte, arquivoMaximo+1)))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
	req.AddCookie(&http.Cookie{Name: sessao.NomeCookie, Value: "adm", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	resp := httptest.NewRecorder()
	h.ServeHTTP(resp, req)
	if resp.Code != http.StatusRequestEntityTooLarge || !strings.Contains(resp.Body.String(), "200 MB") {
		t.Fatalf("resposta = %d %s", resp.Code, resp.Body)
	}
}
