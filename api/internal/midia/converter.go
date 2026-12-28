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

	"github.com/jackc/pgx/v5/pgtype"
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

// converterVoz dá ao ffmpeg o arquivo do disco (o mp4 do Safari tem o índice no fim e não lê por pipe) e devolve outro,
// também no disco, que quem chama fecha.
func (m *Modulo) converterVoz(ctx context.Context, tenant pgtype.UUID, canal string, entrada *Parcial) (*Parcial, string, error) {
	saida, ok := saidaVoz[canal]
	if !ok {
		return nil, "", &RecusadaError{Motivo: fmt.Sprintf("canal %q não aceita voz", canal)}
	}
	dir, err := os.MkdirTemp("", "nm-voz-")
	if err != nil {
		return nil, "", fmt.Errorf("pasta temporária: %w", err)
	}
	defer os.RemoveAll(dir) //nolint:errcheck // limpeza do temporário; falhar não muda o resultado
	para := filepath.Join(dir, "saida"+saida.ext)
	ctx, cancelar := context.WithTimeout(ctx, tempoConversao)
	defer cancelar()
	args := append([]string{"-nostdin", "-v", "error", "-i", entrada.caminho(), "-vn", "-map_metadata", "-1"}, saida.args...)
	cmd := exec.CommandContext(ctx, "ffmpeg", append(args, para)...) //nolint:gosec // argumentos fixos; os caminhos são nossos
	var erros bytes.Buffer
	cmd.Stderr = &erros
	if err := cmd.Run(); err != nil {
		return nil, "", fmt.Errorf("%w: %w: %.300s", ErrConversao, err, erros.String())
	}
	f, err := os.Open(para) //nolint:gosec // caminho do temporário criado aqui
	if err != nil {
		return nil, "", fmt.Errorf("ler saída: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	convertido, err := m.GravarParcial(tenant, f, MaximoUpload)
	if errors.Is(err, ErrArquivoGrande) {
		return nil, "", fmt.Errorf("%w: %w", ErrConversao, err)
	}
	return convertido, saida.mime, err
}

// ConverterVoz passa a gravação do navegador para m4a/aac, que toca em todo navegador (spec 041, item 12).
// Roda fora de transação: o ffmpeg leva segundos e tem o próprio prazo (tempoConversao).
func (m *Modulo) ConverterVoz(ctx context.Context, tenant pgtype.UUID, gravacao *Parcial) (*Parcial, string, error) {
	return m.converterVoz(ctx, tenant, CanalInstagram, gravacao)
}

// EhGravacao diz se o tipo detectado é um contêiner que o navegador grava (webm, mp4, ogg, wav, mp3).
func EhGravacao(mime string) bool { return slices.Contains(entradasVoz, mime) }
