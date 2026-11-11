package minutas

import (
	"context"
	"os/exec"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/transcricao"
)

// Revisão da 056-C2: teto antes de cada parte, retomada sem cobrar de novo e duração ausente no cabeçalho.

// audioDeDuasPartes passa de 10 min (duas partes); 8 kHz deixa o wav pequeno.
func audioDeDuasPartes(t *testing.T) []byte {
	return midiaSintetica(t, "longo.wav", "-f", "lavfi", "-i", "sine=frequency=440:duration=605:sample_rate=8000")
}

// webmSemDuracao sai do ffmpeg por pipe, como o MediaRecorder do navegador: sem Duration no cabeçalho.
func webmSemDuracao(t *testing.T, fonte string) []byte {
	t.Helper()
	precisa(t, "ffmpeg", "ffprobe")
	b, err := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-f", "lavfi", "-i", fonte, //nolint:gosec // argumentos do teste
		"-c:a", "libopus", "-f", "webm", "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// transcritorRoteiro devolve um resultado por chamada, na ordem.
type transcritorRoteiro struct {
	passos   []error
	chamadas int
}

func (f *transcritorRoteiro) Transcrever(context.Context, string, []byte) (transcricao.Resultado, error) {
	err := f.passos[f.chamadas]
	f.chamadas++
	return transcricao.Resultado{Texto: "trecho", CustoCentavos: 1}, err
}

func TestMidia_TetoAntesDeCadaParte(t *testing.T) {
	bc := novaBancada(t)
	id, _ := bc.subirMidia(t, "longo.wav", audioDeDuasPartes(t))
	f := &transcritorFalso{texto: "primeira parte"}
	teto := &tetoFalso{}
	tt := teto.teto()
	somar := tt.Somar
	tt.Somar = func(ctx context.Context, tenant pgtype.UUID, c float64) { somar(ctx, tenant, c); teto.estourado = true }
	if err := bc.transcreverJob(t, NovoTranscrevedor(bc.arq, f, tt), id, 1); err != nil {
		t.Fatal(err)
	}
	if estado, motivo, _, _ := bc.estado(t, id); estado != arqIlegivel || motivo != motivoTeto {
		t.Errorf("documento = %s %q", estado, motivo)
	}
	if f.chamadas != 1 {
		t.Errorf("chamadas = %d, quero 1: a segunda parte não pode ir depois do teto", f.chamadas)
	}
}

// A nova tentativa retoma da parte seguinte: a primeira não é transcrita nem cobrada de novo.
func TestMidia_RetomaSemCobrarDeNovo(t *testing.T) {
	bc := novaBancada(t)
	id, _ := bc.subirMidia(t, "longo.wav", audioDeDuasPartes(t))
	f := &transcritorRoteiro{passos: []error{nil, transcricao.ErrIndisponivel, nil}}
	teto := &tetoFalso{}
	w := NovoTranscrevedor(bc.arq, f, teto.teto())
	if err := bc.transcreverJob(t, w, id, 1); err == nil {
		t.Fatal("quero nova tentativa na falha da segunda parte")
	}
	if err := bc.transcreverJob(t, w, id, 2); err != nil {
		t.Fatal(err)
	}
	estado, _, texto, dur := bc.estado(t, id)
	if estado != arqPronto || texto != "trecho\n\ntrecho" || dur.Int32 != 605 {
		t.Errorf("documento = %s %q %v", estado, texto, dur)
	}
	if f.chamadas != 3 || teto.somado != 2 {
		t.Errorf("chamadas = %d, somado = %v; quero 3 e 2", f.chamadas, teto.somado)
	}
}

// Webm sem Duration: a duração vem da decodificação, e o silêncio não é presumido.
func TestMidia_WebmSemDuracaoNoCabecalho(t *testing.T) {
	bc := novaBancada(t)
	id, _ := bc.subirMidia(t, "gravacao.webm", webmSemDuracao(t, "sine=frequency=440:duration=3"))
	f := &transcritorFalso{texto: "fala gravada"}
	if err := bc.transcreverJob(t, NovoTranscrevedor(bc.arq, f, (&tetoFalso{}).teto()), id, 1); err != nil {
		t.Fatal(err)
	}
	estado, _, texto, dur := bc.estado(t, id)
	if estado != arqPronto || texto != "fala gravada" || dur.Int32 != 3 {
		t.Errorf("documento = %s %q %v", estado, texto, dur)
	}
	longo, _ := bc.subirMidia(t, "longa.webm", webmSemDuracao(t, "sine=frequency=300:duration=4"))
	w := NovoTranscrevedor(bc.arq, f, (&tetoFalso{}).teto())
	w.maximo = 2
	if err := bc.transcreverJob(t, w, longo, 1); err != nil {
		t.Fatal(err)
	}
	if estado, motivo, _, _ := bc.estado(t, longo); estado != arqIlegivel || motivo != motivoLongo {
		t.Errorf("webm acima do limite = %s %q", estado, motivo)
	}
}
