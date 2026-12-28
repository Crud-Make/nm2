package midia

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// tenantDeTeste basta para a pasta no disco; estes testes não usam o banco.
var tenantDeTeste = pgtype.UUID{Bytes: [16]byte{1}, Valid: true}

// gravacao gera com o próprio ffmpeg um áudio curto no formato que o navegador grava.
func gravacao(t *testing.T, ext string) []byte {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("sem ffmpeg na máquina: a conversão não foi testada")
	}
	saida := filepath.Join(t.TempDir(), "gravacao"+ext)
	cmd := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-f", "lavfi", "-i", "sine=d=1", "-ac", "2", saida) //nolint:gosec // caminho do TempDir do teste
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("gerar gravação: %v: %s", err, out)
	}
	dados, err := os.ReadFile(saida) //nolint:gosec // caminho do TempDir do teste
	if err != nil {
		t.Fatal(err)
	}
	return dados
}

// canais conta os canais de áudio pelo ffprobe, para provar o mono que a nota de voz exige.
func canais(t *testing.T, dados []byte) string {
	t.Helper()
	arq := filepath.Join(t.TempDir(), "saida")
	if err := os.WriteFile(arq, dados, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), "ffprobe", "-v", "error", "-show_entries", "stream=channels,codec_name", //nolint:gosec // caminho do TempDir do teste
		"-of", "csv=p=0", arq).Output()
	if err != nil {
		t.Fatalf("ffprobe: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// Spec 005, cenário 7: WhatsApp recebe ogg/opus mono; Instagram, m4a (aac).
func TestPreparar_VozConvertida(t *testing.T) {
	m := novoModulo(t, nil)
	casos := []struct{ canal, ext, mime, codec string }{
		{CanalWhatsApp, ".webm", "audio/ogg", "opus,1"},
		{CanalWhatsApp, ".mp4", "audio/ogg", "opus,1"},
		{CanalInstagram, ".webm", "audio/mp4", "aac,1"},
	}
	for _, c := range casos {
		t.Run(c.canal+c.ext, func(t *testing.T) {
			p, err := m.Preparar(t.Context(), tenantDeTeste, c.canal, bytes.NewReader(gravacao(t, c.ext)), "gravacao"+c.ext, true)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Arquivo.Fechar()
			if p.Tipo != TipoAudio || p.Mime != c.mime || p.NomeArquivo != "" {
				t.Fatalf("Pronta = %+v", p)
			}
			dados, err := p.Arquivo.Ler(MaximoUpload)
			if err != nil {
				t.Fatal(err)
			}
			if got := canais(t, dados); got != c.codec {
				t.Errorf("codec,canais = %q, quero %q", got, c.codec)
			}
		})
	}
}

func TestPreparar_Recusas(t *testing.T) {
	m := novoModulo(t, nil)
	png := []byte("\x89PNG\r\n\x1a\n0000")
	casos := []struct {
		nome  string
		canal string
		dados []byte
		voz   bool
	}{
		{"imagem como voz", CanalWhatsApp, png, true},
		{"arquivo vazio", CanalWhatsApp, nil, false},
		{"executável", CanalWhatsApp, []byte("MZ\x90\x00binario"), false},
		{"docx no instagram", CanalInstagram, []byte("PK\x03\x04zip"), false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := m.Preparar(t.Context(), tenantDeTeste, c.canal, bytes.NewReader(c.dados), "x.docx", c.voz)
			var recusada *RecusadaError
			if !errors.As(err, &recusada) {
				t.Fatalf("Preparar = %v, quero RecusadaError", err)
			}
		})
	}
}

func TestPreparar_DocumentoGuardaNome(t *testing.T) {
	p, err := novoModulo(t, nil).Preparar(t.Context(), tenantDeTeste, CanalWhatsApp, strings.NewReader("%PDF-1.7\n"), "../Contrato.pdf", false)
	if err != nil {
		t.Fatal(err)
	}
	if p.Tipo != TipoDocumento || p.Mime != "application/pdf" || p.NomeArquivo != "Contrato.pdf" {
		t.Fatalf("Pronta = %+v", p)
	}
}

func TestPreparar_VozCorrompidaFalhaNaConversao(t *testing.T) {
	gravacao(t, ".webm") // só para pular sem ffmpeg
	_, err := novoModulo(t, nil).Preparar(t.Context(), tenantDeTeste, CanalWhatsApp, strings.NewReader("\x1a\x45\xdf\xa3lixo"), "", true)
	if !errors.Is(err, ErrConversao) {
		t.Fatalf("Preparar = %v, quero ErrConversao", err)
	}
}
