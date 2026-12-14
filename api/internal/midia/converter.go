package midia

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"
)

// tempoConversao cobre 15 min de gravação (spec 005, cenário 8) com folga.
const tempoConversao = 60 * time.Second

// saidaVoz é o formato de nota de voz de cada canal (decisão 008).
var saidaVoz = map[string]struct {
	mime, ext string
	args      []string
}{
	// Opus mono a 16 kbit/s: até ~4 min ficam abaixo dos 512 KB em que o WhatsApp mostra o play (audio-messages).
	CanalWhatsApp:  {"audio/ogg", ".ogg", []string{"-ac", "1", "-c:a", "libopus", "-b:a", "16k", "-application", "voip", "-f", "ogg"}},
	CanalEvolution: {"audio/ogg", ".ogg", []string{"-ac", "1", "-c:a", "libopus", "-b:a", "16k", "-application", "voip", "-f", "ogg"}},
	CanalInstagram: {"audio/mp4", ".m4a", []string{"-ac", "1", "-c:a", "aac", "-b:a", "64k", "-movflags", "+faststart", "-f", "ipod"}},
}

// entradasVoz são os contêineres que um navegador grava: webm (Chrome, Firefox), mp4 (Safari) e ogg.
var entradasVoz = []string{"video/webm", "video/mp4", "audio/ogg", "audio/wave", "audio/mpeg"}

// ErrConversao é o ffmpeg que falhou ou estourou o tempo; a gravação não virou nota de voz.
var ErrConversao = errors.New("conversão do áudio falhou")

// converterVoz passa pelo ffmpeg com arquivos temporários: o mp4 do Safari tem o índice no fim e não lê por pipe.
func converterVoz(ctx context.Context, canal string, entrada []byte) ([]byte, string, error) {
	saida, ok := saidaVoz[canal]
	if !ok {
		return nil, "", &RecusadaError{Motivo: fmt.Sprintf("canal %q não aceita voz", canal)}
	}
	dir, err := os.MkdirTemp("", "nm-voz-")
	if err != nil {
		return nil, "", fmt.Errorf("pasta temporária: %w", err)
	}
	defer os.RemoveAll(dir) //nolint:errcheck // limpeza do temporário; falhar não muda o resultado
	de, para := filepath.Join(dir, "entrada"), filepath.Join(dir, "saida"+saida.ext)
	if err := os.WriteFile(de, entrada, 0o600); err != nil {
		return nil, "", fmt.Errorf("gravar entrada: %w", err)
	}
	ctx, cancelar := context.WithTimeout(ctx, tempoConversao)
	defer cancelar()
	args := append([]string{"-nostdin", "-v", "error", "-i", de, "-vn", "-map_metadata", "-1"}, saida.args...)
	cmd := exec.CommandContext(ctx, "ffmpeg", append(args, para)...) //nolint:gosec // argumentos fixos; os caminhos são do temporário
	var erros bytes.Buffer
	cmd.Stderr = &erros
	if err := cmd.Run(); err != nil {
		return nil, "", fmt.Errorf("%w: %w: %.300s", ErrConversao, err, erros.String())
	}
	convertido, err := os.ReadFile(para) //nolint:gosec // caminho do temporário criado aqui
	if err != nil {
		return nil, "", fmt.Errorf("ler saída: %w", err)
	}
	return convertido, saida.mime, nil
}

// ConverterVoz passa a gravação do navegador para m4a/aac, que toca em todo navegador (spec 041, item 12).
// Roda fora de transação: o ffmpeg leva segundos e tem o próprio prazo (tempoConversao).
func (m *Modulo) ConverterVoz(ctx context.Context, dados []byte) ([]byte, string, error) {
	return converterVoz(ctx, CanalInstagram, dados)
}

// EhGravacao diz se o tipo detectado é um contêiner que o navegador grava (webm, mp4, ogg, wav, mp3).
func EhGravacao(mime string) bool { return slices.Contains(entradasVoz, mime) }
