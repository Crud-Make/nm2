package planilha

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// sofficeDeTeste converte como as minutas: soffice sem tela, perfil próprio, numa pasta temporária.
type sofficeDeTeste struct{ dir string }

func (s sofficeDeTeste) converter(ctx context.Context, nome string, conteudo []byte) ([]byte, error) {
	entrada := filepath.Join(s.dir, nome)
	if err := os.WriteFile(entrada, conteudo, 0o600); err != nil {
		return nil, err
	}
	ctx, cancelar := context.WithTimeout(ctx, 90*time.Second)
	defer cancelar()
	perfil := "file://" + filepath.Join(s.dir, "perfil")
	saida, err := exec.CommandContext(ctx, "soffice", "--headless", "-env:UserInstallation="+perfil,
		"--convert-to", "pdf", "--outdir", s.dir, entrada).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("soffice %s: %w: %s", nome, err, saida)
	}
	pdf, err := os.ReadFile(filepath.Join(s.dir, nome[:len(nome)-len(filepath.Ext(nome))]+".pdf"))
	if err != nil {
		return nil, fmt.Errorf("soffice não gerou o pdf de %s: %w: %s", nome, err, saida)
	}
	return pdf, nil
}

func (s sofficeDeTeste) PDFDeDocx(ctx context.Context, _ pgtype.UUID, docx []byte) ([]byte, error) {
	return s.converter(ctx, "calculo.docx", docx)
}

// TestAbreNoLibreOffice prova que o LibreOffice abre o .xlsx e o .docx (converte os dois em PDF).
// Com PLANILHA_EXEMPLOS, grava os três arquivos de exemplo nessa pasta.
func TestAbreNoLibreOffice(t *testing.T) {
	if _, err := exec.LookPath("soffice"); err != nil {
		t.Skip("sem soffice")
	}
	s := sofficeDeTeste{dir: t.TempDir()}
	g := Novo(timbradoDeTeste{novoTimbrado(t)}, s)
	c := calculoDeExemplo()
	ctx := context.Background()
	arquivos := map[string][]byte{}
	for _, formato := range []string{"xlsx", "docx", "pdf"} {
		b, _, err := g.Gerar(ctx, pgtype.UUID{}, formato, c)
		if err != nil {
			t.Fatalf("Gerar %s: %v", formato, err)
		}
		arquivos[formato] = b
	}
	pdfDoXLSX, err := s.converter(ctx, "planilha.xlsx", arquivos["xlsx"])
	if err != nil {
		t.Fatal(err)
	}
	for nome, pdf := range map[string][]byte{"xlsx": pdfDoXLSX, "docx": arquivos["pdf"]} {
		if !bytes.HasPrefix(pdf, []byte("%PDF-")) || len(pdf) < 2000 {
			t.Errorf("pdf do %s inválido (%d bytes)", nome, len(pdf))
		}
	}
	if dir := os.Getenv("PLANILHA_EXEMPLOS"); dir != "" {
		for formato, b := range arquivos {
			if err := os.WriteFile(filepath.Join(dir, "calculo-exemplo."+formato), b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, "planilha-convertida.pdf"), pdfDoXLSX, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
