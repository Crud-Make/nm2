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
	args := append(append([]string{"-v", "error"}, soArquivo...), "-of", "json",
		"-show_entries", "format=duration:stream=codec_type:stream_disposition=attached_pic", caminho)
	saida, err := exec.CommandContext(ctx, "ffprobe", args...).Output() //nolint:gosec // argumentos fixos; o caminho é do MIDIA_DIR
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
	s.segundos, _ = strconv.ParseFloat(f.Format.Duration, 64) // N/A (webm do navegador) fica 0: a decodificação mede
	return s, nil
}

// soArquivo: ffmpeg e ffprobe só abrem arquivo local, nunca um protocolo de rede apontado de dentro da mídia.
var soArquivo = []string{"-protocol_whitelist", "file,pipe"}

var (
	reInicioSilencio = regexp.MustCompile(`silence_start: (-?[0-9.]+)`)
	reFimSilencio    = regexp.MustCompile(`silence_end: [0-9.]+ \| silence_duration: ([0-9.]+)`)
	reTempo          = regexp.MustCompile(`time=([0-9]+):([0-9]{2}):([0-9]{2}(?:\.[0-9]+)?)`)
)

// decodificado é o que a passada do silencedetect mediu: o tempo decodificado e o silêncio somado.
type decodificado struct {
	segundos float64
	silencio float64
}

// decodificar passa o silencedetect no áudio até o limite (decodificar além dele não muda a resposta); o último
// time= dá a duração do arquivo que não a traz no cabeçalho (o webm do navegador).
func decodificar(ctx context.Context, caminho string, limite float64) (decodificado, error) {
	ctx, cancelar := context.WithTimeout(ctx, tempoDecodificar)
	defer cancelar()
	args := append(append([]string{"-hide_banner"}, soArquivo...), "-i", caminho, "-t", strconv.FormatFloat(limite, 'f', 0, 64),
		"-vn", "-af", "silencedetect=noise=-50dB:d=1", "-f", "null", "-")
	saida, err := exec.CommandContext(ctx, "ffmpeg", args...).CombinedOutput() //nolint:gosec // argumentos fixos; o caminho é do MIDIA_DIR
	if err != nil {
		return decodificado{}, fmt.Errorf("ffmpeg silencedetect: %w", err)
	}
	var d decodificado
	if t := reTempo.FindAllSubmatch(saida, -1); len(t) > 0 {
		ultimo := t[len(t)-1]
		h, _ := strconv.ParseFloat(string(ultimo[1]), 64)
		m, _ := strconv.ParseFloat(string(ultimo[2]), 64)
		sec, _ := strconv.ParseFloat(string(ultimo[3]), 64)
		d.segundos = h*3600 + m*60 + sec
	}
	d.silencio = somarSilencio(saida, d.segundos)
	return d, nil
}

// somarSilencio soma os trechos; o silêncio que vai até o fim pode não ter silence_end.
func somarSilencio(saida []byte, segundos float64) float64 {
	inicios := reInicioSilencio.FindAllSubmatch(saida, -1)
	fins := reFimSilencio.FindAllSubmatch(saida, -1)
	var silencio float64
	for _, f := range fins {
		d, _ := strconv.ParseFloat(string(f[1]), 64)
		silencio += d
	}
	if len(inicios) > len(fins) {
		ini, _ := strconv.ParseFloat(string(inicios[len(inicios)-1][1]), 64)
		silencio += segundos - ini
	}
	return silencio
}

// partir tira o áudio mono 16 kHz em opus baixo, em partes de 10 min na pasta; devolve as partes em ordem.
func partir(ctx context.Context, caminho, pasta string) ([]string, error) {
	ctx, cancelar := context.WithTimeout(ctx, tempoDecodificar)
	defer cancelar()
	args := append(append([]string{"-hide_banner", "-nostats", "-v", "error"}, soArquivo...), "-i", caminho, "-vn", "-ac", "1", "-ar", "16000", "-c:a", "libopus", "-b:a", "24k",
		"-f", "segment", "-segment_time", strconv.Itoa(segundosParte), filepath.Join(pasta, "parte%03d.ogg"))
	saida, err := exec.CommandContext(ctx, "ffmpeg", args...).CombinedOutput() //nolint:gosec // argumentos fixos; os caminhos são do MIDIA_DIR e do temporário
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
