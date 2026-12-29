package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// PDF escaneado (sem camada de texto) vai ao modelo como bloco document (Thiago, 16/12/2026: o Caco lê os escaneados).
// A OpenAI aceita até 50 MB de arquivos por pedido (guia File inputs, "File size limits"): o pedido sai
// em partes de paginasPorParte para a transcrição caber na saída e no prazo de uma chamada (ia.PrazoChamada).
const (
	paginasPorParte = 20
	paginasMaximas  = 60 // 3 partes cabem no prazo do job (prazoIndexar)
	parteMaxima     = 20 << 20
)

// ErrTetoIA é o gasto de IA do mês no teto: o leitor não chama o modelo.
var ErrTetoIA = errors.New("conhecimento: teto de gasto da IA no mês")

// semTextoPorque é o PDF digitalizado fora do limite da leitura por IA: fica sem_texto com o motivo.
type semTextoPorque struct{ detalhe string }

func (e *semTextoPorque) Error() string { return "sem texto: " + e.detalhe }

// Unwrap deixa quem só conhece errSemTexto (validar) tratar como sem texto.
func (e *semTextoPorque) Unwrap() error { return errSemTexto }

// SemTexto é o erro do leitor de mídia que deixa a fonte sem_texto com o motivo, sem nova tentativa.
func SemTexto(motivo string) error { return &semTextoPorque{detalhe: motivo} }

var rePaginas = regexp.MustCompile(`(?m)^Pages:\s+(\d+)`)

// lerPDFEscaneado conta as páginas, divide em partes e junta a transcrição de cada uma; o poppler lê o PDF do disco.
func (s *Servico) lerPDFEscaneado(ctx context.Context, tenant pgtype.UUID, c *io.SectionReader) (string, error) {
	pdf := noDisco(c)
	if pdf == "" {
		return "", errSemTexto
	}
	dir, err := os.MkdirTemp("", "ocr-*")
	if err != nil {
		return "", fmt.Errorf("pasta do ocr: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	ctxCmd, cancelar := context.WithTimeout(ctx, s.prazoPDF)
	defer cancelar()
	info, err := exec.CommandContext(ctxCmd, "pdfinfo", pdf).Output()
	if err != nil {
		return "", fmt.Errorf("pdfinfo: %w", errSemTexto)
	}
	paginas := 0
	if m := rePaginas.FindSubmatch(info); m != nil {
		paginas, _ = strconv.Atoi(string(m[1]))
	}
	if paginas < 1 {
		return "", errSemTexto
	}
	if paginas > paginasMaximas {
		return "", &semTextoPorque{detalhe: fmt.Sprintf("PDF digitalizado com %d páginas: a leitura por IA vai até %d. Divida o arquivo e envie as partes.", paginas, paginasMaximas)}
	}
	var b strings.Builder
	for de := 1; de <= paginas; de += paginasPorParte {
		caminho := pdf
		if paginas > paginasPorParte {
			if caminho, err = recortar(ctxCmd, dir, pdf, de, min(de+paginasPorParte-1, paginas)); err != nil {
				return "", err
			}
		}
		parte, err := lerParteDoPDF(caminho)
		if err != nil {
			return "", err
		}
		texto, err := s.midia.LerPDF(ctx, tenant, parte)
		if err != nil {
			return "", err
		}
		b.WriteString(texto)
		b.WriteString("\n\n")
	}
	if strings.TrimSpace(b.String()) == "" {
		return "", errSemTexto
	}
	return b.String(), nil
}

// lerParteDoPDF carrega a parte que vai ao modelo; confere o tamanho antes.
func lerParteDoPDF(caminho string) ([]byte, error) {
	info, err := os.Stat(caminho)
	if err != nil {
		return nil, fmt.Errorf("ler parte do pdf: %w", err)
	}
	if info.Size() > parteMaxima {
		return nil, &semTextoPorque{detalhe: "PDF digitalizado grande demais para a leitura por IA (acima de 20 MB por parte). Envie em resolução menor."}
	}
	dados, err := os.ReadFile(caminho) //nolint:gosec // caminho do nosso disco
	if err != nil {
		return nil, fmt.Errorf("ler parte do pdf: %w", err)
	}
	return dados, nil
}

// recortar tira as páginas de..ate num PDF novo, com o pdfseparate e o pdfunite do poppler (já na imagem da API).
func recortar(ctx context.Context, dir, pdf string, de, ate int) (string, error) {
	molde := filepath.Join(dir, fmt.Sprintf("p%d-%%d.pdf", de))
	if out, err := exec.CommandContext(ctx, "pdfseparate", "-f", strconv.Itoa(de), "-l", strconv.Itoa(ate), pdf, molde).CombinedOutput(); err != nil {
		return "", fmt.Errorf("pdfseparate: %w: %s", err, out)
	}
	args := make([]string, 0, ate-de+2)
	for p := de; p <= ate; p++ {
		args = append(args, fmt.Sprintf(molde, p))
	}
	saida := filepath.Join(dir, fmt.Sprintf("parte%d.pdf", de))
	if out, err := exec.CommandContext(ctx, "pdfunite", append(args, saida)...).CombinedOutput(); err != nil {
		return "", fmt.Errorf("pdfunite: %w: %s", err, out)
	}
	return saida, nil
}
