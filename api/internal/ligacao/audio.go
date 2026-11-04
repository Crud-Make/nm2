package ligacao

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// AudioMaximo é o limite do contrato (25 MB, o mesmo do provedor de transcrição).
const AudioMaximo = 25 << 20

// tempoFFprobe: ler o cabeçalho de 25 MB leva bem menos que isso.
const tempoFFprobe = 30 * time.Second

// formato é o áudio reconhecido pelo conteúdo: o mime servido e a extensão que o provedor pede no nome.
type formato struct{ mime, ext string }

// tipoAudio reconhece mp3, m4a, ogg/opus, wav e webm pelos bytes, nunca pelo nome do arquivo.
func tipoAudio(d []byte) (formato, bool) {
	switch {
	case bytes.HasPrefix(d, []byte("ID3")), len(d) > 1 && d[0] == 0xFF && d[1]&0xE0 == 0xE0:
		return formato{"audio/mpeg", ".mp3"}, true
	case len(d) >= 12 && string(d[4:8]) == "ftyp":
		return formato{"audio/mp4", ".m4a"}, true
	case bytes.HasPrefix(d, []byte("OggS")):
		return formato{"audio/ogg", ".ogg"}, true
	case len(d) >= 12 && string(d[:4]) == "RIFF" && string(d[8:12]) == "WAVE":
		return formato{"audio/wav", ".wav"}, true
	case bytes.HasPrefix(d, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return formato{"audio/webm", ".webm"}, true
	}
	return formato{}, false
}

// duracaoFFprobe lê a duração do arquivo (ffprobe, na imagem pela decisão 008); falhar é áudio inválido.
func duracaoFFprobe(ctx context.Context, audio []byte) (float64, error) {
	dir, err := os.MkdirTemp("", "nm-ligacao-")
	if err != nil {
		return 0, fmt.Errorf("pasta temporária: %w", err)
	}
	defer os.RemoveAll(dir) //nolint:errcheck // limpeza do temporário
	arq := filepath.Join(dir, "audio")
	if err := os.WriteFile(arq, audio, 0o600); err != nil {
		return 0, fmt.Errorf("gravar temporário: %w", err)
	}
	ctx, cancelar := context.WithTimeout(ctx, tempoFFprobe)
	defer cancelar()
	saida, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-show_entries", "format=duration", //nolint:gosec // argumentos fixos; o caminho é do temporário
		"-of", "default=noprint_wrappers=1:nokey=1", arq).Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe: %w", err)
	}
	seg, err := strconv.ParseFloat(strings.TrimSpace(string(saida)), 64)
	if err != nil || seg < 0 {
		return 0, errors.New("ffprobe: duração ilegível")
	}
	return seg, nil
}

func caminhoAudio(tenant, midia pgtype.UUID) string {
	return path.Join(tenant.String(), "ligacoes", midia.String())
}

// gravarAudio grava cifrado, com o tenant como dado associado (seguranca.md).
func (s *Servico) gravarAudio(tenant, midia pgtype.UUID, audio []byte) error {
	cifrado, err := s.cifra.Cifrar(audio, []byte(tenant.String()))
	if err != nil {
		return fmt.Errorf("cifrar áudio: %w", err)
	}
	if err := s.raiz.MkdirAll(path.Join(tenant.String(), "ligacoes"), 0o700); err != nil {
		return fmt.Errorf("criar pasta: %w", err)
	}
	if err := s.raiz.WriteFile(caminhoAudio(tenant, midia), cifrado, 0o600); err != nil {
		return fmt.Errorf("gravar áudio: %w", err)
	}
	return nil
}

// lerAudio devolve o áudio decifrado e o formato.
func (s *Servico) lerAudio(tenant, midia pgtype.UUID) ([]byte, formato, error) {
	cifrado, err := s.raiz.ReadFile(caminhoAudio(tenant, midia))
	if errors.Is(err, os.ErrNotExist) {
		return nil, formato{}, ErrNaoEncontrado
	}
	if err != nil {
		return nil, formato{}, fmt.Errorf("ler áudio: %w", err)
	}
	audio, err := s.cifra.Decifrar(cifrado, []byte(tenant.String()))
	if err != nil {
		return nil, formato{}, fmt.Errorf("decifrar áudio: %w", err)
	}
	f, _ := tipoAudio(audio) // conferido no envio
	return audio, f, nil
}
