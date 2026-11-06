package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

// Prazos do ffmpeg e do ffprobe (decisão 008): o ffprobe só lê o cabeçalho; o silencedetect e a conversão decodificam
// até 2 h de áudio, bem abaixo disso.
const (
	tempoSondar      = 30 * time.Second
	tempoDecodificar = 30 * time.Minute
	segundosParte    = 600 // partes de 10 min, cada uma bem abaixo dos 25 MB do Whisper
)

// sondagem é o que o ffprobe diz do arquivo: a duração e as trilhas (a capa do mp3 não conta como vídeo).
type sondagem struct {
	segundos float64
	audio    bool
	video    bool
}

// saidaFFprobe é o JSON de -show_entries format=duration:stream=codec_type:stream_disposition=attached_pic.
type saidaFFprobe struct {
	Streams []struct {
		CodecType   string `json:"codec_type"`
		Disposition struct {
			AttachedPic int `json:"attached_pic"`
		} `json:"disposition"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

// sondar roda o ffprobe; erro é arquivo que não é mídia (ou o ffprobe ausente).
func sondar(ctx context.Context, caminho string) (sondagem, error) {
	ctx, cancelar := context.WithTimeout(ctx, tempoSondar)
	defer cancelar()
	saida, err := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-of", "json", //nolint:gosec // argumentos fixos; o caminho é do MIDIA_DIR
		"-show_entries", "format=duration:stream=codec_type:stream_disposition=attached_pic", caminho).Output()
	if err != nil {
		return sondagem{}, fmt.Errorf("ffprobe: %w", err)
	}
	var f saidaFFprobe
	if err := json.Unmarshal(saida, &f); err != nil {
		return sondagem{}, fmt.Errorf("ffprobe: saída: %w", err)
	}
	var s sondagem
	for _, t := range f.Streams {
		s.audio = s.audio || t.CodecType == "audio"
		s.video = s.video || (t.CodecType == "video" && t.Disposition.AttachedPic == 0)
	}
	if !s.audio && !s.video {
		return s, errors.New("ffprobe: sem trilha de áudio nem de vídeo")
	}
	s.segundos, _ = strconv.ParseFloat(f.Format.Duration, 64) // sem duração no cabeçalho fica 0
	return s, nil
}

var (
	reInicioSilencio = regexp.MustCompile(`silence_start: (-?[0-9.]+)`)
	reFimSilencio    = regexp.MustCompile(`silence_end: [0-9.]+ \| silence_duration: ([0-9.]+)`)
)

// soSilencio passa o silencedetect no áudio inteiro: só silêncio é o silêncio somado cobrindo a duração toda.
func soSilencio(ctx context.Context, caminho string, segundos float64) (bool, error) {
	ctx, cancelar := context.WithTimeout(ctx, tempoDecodificar)
	defer cancelar()
	saida, err := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-nostats", "-i", caminho, //nolint:gosec // argumentos fixos; o caminho é do MIDIA_DIR
		"-vn", "-af", "silencedetect=noise=-50dB:d=1", "-f", "null", "-").CombinedOutput()
	if err != nil {
		return false, fmt.Errorf("ffmpeg silencedetect: %w", err)
	}
	inicios := reInicioSilencio.FindAllSubmatch(saida, -1)
	fins := reFimSilencio.FindAllSubmatch(saida, -1)
	var silencio float64
	for _, f := range fins {
		d, _ := strconv.ParseFloat(string(f[1]), 64)
		silencio += d
	}
	if len(inicios) > len(fins) { // o silêncio que vai até o fim pode não ter silence_end
		ini, _ := strconv.ParseFloat(string(inicios[len(inicios)-1][1]), 64)
		silencio += segundos - ini
	}
	return silencio >= segundos-1, nil
}

// partir tira o áudio mono 16 kHz em opus baixo, em partes de 10 min na pasta; devolve as partes em ordem.
func partir(ctx context.Context, caminho, pasta string) ([]string, error) {
	ctx, cancelar := context.WithTimeout(ctx, tempoDecodificar)
	defer cancelar()
	saida, err := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-nostats", "-v", "error", "-i", caminho, //nolint:gosec // argumentos fixos; os caminhos são do MIDIA_DIR e do temporário
		"-vn", "-ac", "1", "-ar", "16000", "-c:a", "libopus", "-b:a", "24k",
		"-f", "segment", "-segment_time", strconv.Itoa(segundosParte), filepath.Join(pasta, "parte%03d.ogg")).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg partir: %w: %s", err, saida)
	}
	partes, err := filepath.Glob(filepath.Join(pasta, "parte*.ogg"))
	if err != nil {
		return nil, fmt.Errorf("listar partes: %w", err)
	}
	if len(partes) == 0 {
		return nil, errors.New("ffmpeg partir: nenhuma parte")
	}
	return partes, nil
}

// lerParte lê uma parte para mandar ao provedor; cada uma tem poucos MB.
func lerParte(caminho string) ([]byte, error) {
	b, err := os.ReadFile(caminho) //nolint:gosec // caminho do temporário criado pelo job
	if err != nil {
		return nil, fmt.Errorf("ler parte: %w", err)
	}
	return b, nil
}
