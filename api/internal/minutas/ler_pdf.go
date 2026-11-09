package minutas

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// tempoPorComando limita cada chamada ao poppler e ao tesseract (decisão 011).
const tempoPorComando = 2 * time.Minute

// extracao é o resultado que vai para MarcarExtracao.
type extracao struct {
	estado  string
	texto   string
	paginas int32
	motivo  string
	// trechoEscondido é o começo do texto invisível ou dirigido à IA que saiu do texto (spec 056, item 24).
	trechoEscondido string
}

// falhaComando é o binário que rodou e saiu com erro: o arquivo é que não serve (não adianta repetir).
type falhaComando struct {
	saidaErro string
}

func (f *falhaComando) Error() string { return "comando falhou: " + f.saidaErro }

var paginasDoInfo = regexp.MustCompile(`(?m)^Pages:\s+(\d+)`)

// lerPDF: pdftotext primeiro; texto vazio é PDF digitalizado e vai para o OCR página a página.
func lerPDF(ctx context.Context, caminho string) (extracao, error) {
	info, err := rodar(ctx, "pdfinfo", caminho)
	if falha, ok := errors.AsType[*falhaComando](err); ok {
		return ilegivel(falha), nil
	}
	if err != nil {
		return extracao{}, err
	}
	m := paginasDoInfo.FindSubmatch(info)
	if m == nil {
		return extracao{estado: arqIlegivel, motivo: "PDF sem páginas"}, nil
	}
	paginas, _ := strconv.Atoi(string(m[1])) // o regex só deixa dígitos
	if paginas > paginasMaximo {
		return extracao{estado: arqGrande, paginas: int32(paginas), motivo: fmt.Sprintf("%d páginas; o limite é %d", paginas, paginasMaximo)}, nil //nolint:gosec // até 2000
	}
	return textoDoPDF(ctx, caminho, paginas)
}

// textoDoPDF: pdftotext sem o texto escondido; texto vazio é PDF digitalizado e vai para o OCR página a página.
func textoDoPDF(ctx context.Context, caminho string, paginas int) (extracao, error) {
	texto, err := rodar(ctx, "pdftotext", "-enc", "UTF-8", caminho, "-")
	if falha, ok := errors.AsType[*falhaComando](err); ok {
		return ilegivel(falha), nil
	}
	if err != nil {
		return extracao{}, err
	}
	var invisiveis []string
	if len(bytes.TrimSpace(texto)) == 0 {
		if texto, err = ocr(ctx, caminho, paginas); err != nil {
			return extracao{}, err
		}
	} else if invisiveis, err = lerInvisiveis(ctx, caminho); err != nil {
		return extracao{}, err
	}
	limpo, retirados, separou := semEscondido(string(texto), invisiveis)
	r := comTexto(limpo, int32(paginas)) //nolint:gosec // até 2000
	if !separou {
		r = extracao{estado: arqIlegivel, paginas: int32(paginas), motivo: motivoEscondidoInseparavel} //nolint:gosec // até 2000
	}
	r.trechoEscondido = trechoOculto(retirados)
	return r, nil
}

// lerInvisiveis pede ao pdftohtml a cor, o tamanho e a posição de cada trecho (zoom 1: em pontos).
func lerInvisiveis(ctx context.Context, caminho string) ([]string, error) {
	bruto, err := rodar(ctx, "pdftohtml", "-xml", "-i", "-zoom", "1", "-q", "-stdout", caminho)
	if err != nil {
		return nil, err
	}
	return trechosInvisiveis(bruto)
}

// ocr renderiza cada página com o pdftoppm e lê com o tesseract em português.
func ocr(ctx context.Context, caminho string, paginas int) ([]byte, error) {
	dir, err := os.MkdirTemp("", "minutas-ocr-")
	if err != nil {
		return nil, fmt.Errorf("pasta do ocr: %w", err)
	}
	defer os.RemoveAll(dir) //nolint:errcheck // temporário
	var texto bytes.Buffer
	for p := 1; p <= paginas; p++ {
		pagina := strconv.Itoa(p)
		prefixo := filepath.Join(dir, "p"+pagina)
		if _, err := rodar(ctx, "pdftoppm", "-r", "300", "-gray", "-png", "-f", pagina, "-l", pagina, "-singlefile", caminho, prefixo); err != nil {
			return nil, fmt.Errorf("renderizar página %d: %w", p, err)
		}
		lido, err := rodar(ctx, "tesseract", prefixo+".png", "stdout", "-l", "por")
		if err != nil {
			return nil, fmt.Errorf("ocr da página %d: %w", p, err)
		}
		texto.Write(lido)
		texto.WriteByte('\f')
		_ = os.Remove(prefixo + ".png") // libera o disco antes da próxima página
	}
	return texto.Bytes(), nil
}

// rodar executa o binário com timeout; saída com erro vira falhaComando, binário ausente ou timeout fica como está.
func rodar(ctx context.Context, nome string, args ...string) ([]byte, error) {
	ctx, cancelar := context.WithTimeout(ctx, tempoPorComando)
	defer cancelar()
	var saidaErro bytes.Buffer
	cmd := exec.CommandContext(ctx, nome, args...) //nolint:gosec // nome é poppler ou tesseract fixo neste arquivo; os caminhos são do MIDIA_DIR
	cmd.Stderr = &saidaErro
	saida, err := cmd.Output()
	if _, saiu := errors.AsType[*exec.ExitError](err); saiu && ctx.Err() == nil {
		return nil, &falhaComando{saidaErro: strings.TrimSpace(saidaErro.String())}
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", nome, err)
	}
	return saida, nil
}

// ilegivel traduz o erro do poppler no motivo que a tela mostra.
func ilegivel(f *falhaComando) extracao {
	motivo := "PDF corrompido ou ilegível"
	if strings.Contains(strings.ToLower(f.saidaErro), "password") {
		motivo = "PDF protegido por senha"
	}
	return extracao{estado: arqIlegivel, motivo: motivo}
}

// comTexto limpa o que o Postgres não aceita em text (NUL e UTF-8 inválido); sem texto, ilegível.
func comTexto(texto string, paginas int32) extracao {
	texto = strings.ToValidUTF8(strings.ReplaceAll(texto, "\x00", ""), "")
	if strings.TrimSpace(strings.ReplaceAll(texto, "\f", "")) == "" {
		return extracao{estado: arqIlegivel, paginas: paginas, motivo: "sem texto legível, nem pelo OCR"}
	}
	return extracao{estado: arqPronto, texto: texto, paginas: paginas}
}
