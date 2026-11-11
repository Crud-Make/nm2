package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// tempoPDF é o limite de uma conversão no LibreOffice (decisão 023).
const tempoPDF = 60 * time.Second

var (
	// ErrPDFOcupado é outra conversão do mesmo escritório em andamento: vira 503.
	ErrPDFOcupado = errors.New("minutas: outra conversão para PDF do escritório em andamento")
	// ErrPDFIndisponivel é a conversão que passou do tempo ou falhou: vira 503, com o .docx ainda disponível.
	ErrPDFIndisponivel = errors.New("minutas: não foi possível gerar o PDF")
)

// ExportarPDF converte no servidor o mesmo .docx do download (inclusive o do Molde), um por vez por escritório.
func (m *Modulo) ExportarPDF(ctx context.Context, q Quem, id pgtype.UUID) ([]byte, error) {
	mi, docx, comTimbrado, err := m.docxDaVersao(ctx, q, id)
	if err != nil {
		return nil, err
	}
	if _, ocupado := m.pdfEmCurso.LoadOrStore(q.TenantID, struct{}{}); ocupado {
		return nil, ErrPDFOcupado
	}
	defer m.pdfEmCurso.Delete(q.TenantID)
	pdf, err := paraPDF(ctx, docx)
	if err != nil {
		return nil, err
	}
	if err := m.registrarExportacao(ctx, q.TenantID, id, mi, formatoPDF, comTimbrado); err != nil {
		return nil, err
	}
	return pdf, nil
}

// paraPDF roda o soffice sem tela numa pasta temporária do pedido, com perfil próprio para dois pedidos não brigarem.
func paraPDF(ctx context.Context, docx []byte) ([]byte, error) {
	dir, err := os.MkdirTemp("", "minutas-pdf-")
	if err != nil {
		return nil, fmt.Errorf("pasta do pdf: %w", err)
	}
	defer os.RemoveAll(dir) //nolint:errcheck // temporário
	entrada := filepath.Join(dir, "minuta.docx")
	if err := os.WriteFile(entrada, docx, 0o600); err != nil {
		return nil, fmt.Errorf("gravar docx do pdf: %w", err)
	}
	ctx, cancelar := context.WithTimeout(ctx, tempoPDF)
	defer cancelar()
	perfil := (&url.URL{Scheme: "file", Path: filepath.Join(dir, "perfil")}).String()
	cmd := exec.CommandContext(ctx, "soffice", "--headless", "-env:UserInstallation="+perfil, //nolint:gosec // binário fixo; caminhos da pasta temporária
		"--convert-to", "pdf", "--outdir", dir, entrada)
	// Ambiente mínimo: o soffice não herda as chaves nem a URL do banco do servidor.
	cmd.Env = ambienteSoffice(dir)
	// O soffice abre filhos: o grupo inteiro morre no estouro.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	saida, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("%w: passou de %s", ErrPDFIndisponivel, tempoPDF)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: soffice: %w: %s", ErrPDFIndisponivel, err, strings.TrimSpace(string(saida)))
	}
	pdf, err := os.ReadFile(filepath.Join(dir, "minuta.pdf")) //nolint:gosec // pasta temporária deste pedido
	if err != nil {
		return nil, fmt.Errorf("%w: soffice não gerou o pdf: %s", ErrPDFIndisponivel, strings.TrimSpace(string(saida)))
	}
	return pdf, nil
}

// ambienteSoffice é o PATH do servidor e o HOME na pasta temporária do pedido; mais nada.
func ambienteSoffice(dir string) []string {
	return []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir}
}

func (m *Modulo) exportarPDFHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	arquivo, err := m.ExportarPDF(r.Context(), quemDe(r), id)
	switch {
	case errors.Is(err, ErrPDFOcupado):
		sessao.Problema(w, http.StatusServiceUnavailable, "outra conversao em andamento, tente de novo")
		return
	case errors.Is(err, ErrPDFIndisponivel):
		slog.ErrorContext(r.Context(), "minutas: exportar pdf", "minuta_id", id.String(), "erro", err)
		sessao.Problema(w, http.StatusServiceUnavailable, "nao foi possivel gerar o PDF, tente de novo; o .docx continua disponivel")
		return
	case err != nil:
		responderExportacao(w, r, "exportar pdf", err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="minuta-`+id.String()+`.pdf"`)
	if _, err := w.Write(arquivo); err != nil {
		slog.WarnContext(r.Context(), "minutas: escrever pdf", "erro", err)
	}
}
