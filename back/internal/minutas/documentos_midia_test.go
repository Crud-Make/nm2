package minutas

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/transcricao"
)

// Áudio e vídeo do processo (spec 056-C2, cenário 32) com ffmpeg de verdade e a transcrição falsa.

// midiaSintetica gera um arquivo curto pelo ffmpeg (lavfi): entrada é a lista de argumentos antes da saída.
func midiaSintetica(t *testing.T, nome string, args ...string) []byte {
	t.Helper()
	precisa(t, "ffmpeg", "ffprobe")
	saida := filepath.Join(t.TempDir(), nome)
	cmd := exec.CommandContext(t.Context(), "ffmpeg", append(append([]string{"-v", "error"}, args...), saida)...) //nolint:gosec // argumentos do teste
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v: %s", err, b)
	}
	b, err := os.ReadFile(saida) //nolint:gosec // temporário do teste
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func audioComTom(t *testing.T) []byte {
	return midiaSintetica(t, "tom.wav", "-f", "lavfi", "-i", "sine=frequency=440:duration=3")
}

func audioMudo(t *testing.T) []byte {
	return midiaSintetica(t, "mudo.wav", "-f", "lavfi", "-i", "anullsrc=r=16000:cl=mono", "-t", "3")
}

func videoComTom(t *testing.T) []byte {
	return midiaSintetica(t, "video.mp4", "-f", "lavfi", "-i", "testsrc=duration=2:size=64x64:rate=5",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=2", "-shortest", "-pix_fmt", "yuv420p")
}

func videoMudo(t *testing.T) []byte {
	return midiaSintetica(t, "mudo.mp4", "-f", "lavfi", "-i", "testsrc=duration=2:size=64x64:rate=5", "-pix_fmt", "yuv420p")
}

// transcritorFalso devolve o texto (ou o erro) de cada parte e conta as chamadas.
type transcritorFalso struct {
	texto    string
	err      error
	chamadas int
}

func (f *transcritorFalso) Transcrever(_ context.Context, _ string, _ []byte) (transcricao.Resultado, error) {
	f.chamadas++
	return transcricao.Resultado{Texto: f.texto, CustoCentavos: 0.6}, f.err
}

// tetoFalso estoura quando pedido e soma o gasto.
type tetoFalso struct {
	estourado bool
	somado    float64
}

func (t *tetoFalso) teto() Teto {
	return Teto{
		Estourado: func(context.Context, pgtype.UUID) bool { return t.estourado },
		Somar:     func(_ context.Context, _ pgtype.UUID, c float64) { t.somado += c },
	}
}

func (bc bancada) enviarMidia(t *testing.T, token string, contato pgtype.UUID, nome string, dados []byte) (int, map[string]any) {
	t.Helper()
	corpo, tipo := form(t, nome, dados, map[string]string{"titulo": "Depoimento"})
	return bc.pedir(t, token, http.MethodPost, "/v1/contatos/"+contato.String()+"/documentos-minuta/midia", corpo, tipo)
}

// transcreverJob roda o worker sobre o documento, na tentativa pedida.
func (bc bancada) transcreverJob(t *testing.T, w *Transcrevedor, id string, tentativa int) error {
	t.Helper()
	job := &river.Job[TranscreverArgs]{JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: 5},
		Args: TranscreverArgs{TenantID: bc.a.tenant.String(), ArquivoID: id}}
	return w.Work(t.Context(), job)
}

// estado lê o documento depois do job.
func (bc bancada) estado(t *testing.T, id string) (estado, motivo, texto string, duracao pgtype.Int4) {
	t.Helper()
	err := bc.pool.QueryRow(t.Context(), "SELECT estado, motivo, texto, duracao_seg FROM arquivos_minuta WHERE id = $1", id).
		Scan(&estado, &motivo, &texto, &duracao)
	if err != nil {
		t.Fatal(err)
	}
	return estado, motivo, texto, duracao
}

// subirMidia envia pela rota e devolve o id, já conferindo o 201 em extraindo.
func (bc bancada) subirMidia(t *testing.T, nome string, dados []byte) (string, map[string]any) {
	t.Helper()
	st, m := bc.enviarMidia(t, "a", bc.a.contato, nome, dados)
	if st != http.StatusCreated || m["estado"] != arqExtraindo {
		t.Fatalf("envio = %d %v", st, m)
	}
	return m["id"].(string), m
}

func TestMidia_AudioTranscritoProntoEApagado(t *testing.T) {
	bc := novaBancada(t)
	dados := audioComTom(t)
	id, m := bc.subirMidia(t, "depoimento.wav", dados)
	if m["origem"] != origemAudio || m["mime"] != mimeWAV || m["titulo"] != "Depoimento" {
		t.Errorf("documento = %v", m)
	}
	if _, de := bc.enviarMidia(t, "a", bc.a.contato, "outro.wav", dados); de["id"] != id {
		t.Errorf("mesmo arquivo devolveu outro documento: %v", de)
	}
	f, teto := &transcritorFalso{texto: " A testemunha confirmou. "}, &tetoFalso{}
	if err := bc.transcreverJob(t, NovoTranscrevedor(bc.arq, f, teto.teto()), id, 1); err != nil {
		t.Fatal(err)
	}
	estado, _, texto, dur := bc.estado(t, id)
	if estado != arqPronto || texto != "A testemunha confirmou." || dur.Int32 != 3 {
		t.Errorf("documento = %s %q %v", estado, texto, dur)
	}
	if f.chamadas != 1 || teto.somado != 0.6 {
		t.Errorf("chamadas = %d, somado = %v", f.chamadas, teto.somado)
	}
	if bc.arq.disco.existe(bc.a.tenant.String(), id) {
		t.Error("arquivo original ficou no disco")
	}
	_, lista := bc.pedir(t, "a", http.MethodGet, "/v1/contatos/"+bc.a.contato.String()+"/documentos-minuta", nil, "")
	if d := lista["itens"].([]any)[0].(map[string]any); d["duracaoSeg"] != float64(3) {
		t.Errorf("lista sem a duração: %v", d)
	}
}

func TestMidia_VideoComTrilhaDeImagem(t *testing.T) {
	bc := novaBancada(t)
	_, m := bc.subirMidia(t, "audiencia.mp4", videoComTom(t))
	if m["origem"] != origemVideo || m["mime"] != mimeMP4 {
		t.Errorf("documento = %v", m)
	}
}

// Os ilegíveis do cenário 32 não chamam a transcrição.
func TestMidia_IlegivelSemChamarATranscricao(t *testing.T) {
	bc := novaBancada(t)
	casos := []struct {
		nome   string
		dados  []byte
		ajuste func(*Transcrevedor, *tetoFalso)
		motivo string
	}{
		{"mudo.wav", audioMudo(t), func(*Transcrevedor, *tetoFalso) {}, motivoSemFala},
		{"sem-audio.mp4", videoMudo(t), func(*Transcrevedor, *tetoFalso) {}, motivoSemAudio},
		{"longo.wav", audioComTom(t), func(w *Transcrevedor, _ *tetoFalso) { w.maximo = 2 }, motivoLongo},
		{"teto.mp4", videoComTom(t), func(_ *Transcrevedor, tf *tetoFalso) { tf.estourado = true }, motivoTeto},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			id, _ := bc.subirMidia(t, c.nome, c.dados)
			f, teto := &transcritorFalso{texto: "não devia"}, &tetoFalso{}
			w := NovoTranscrevedor(bc.arq, f, teto.teto())
			c.ajuste(w, teto)
			if err := bc.transcreverJob(t, w, id, 1); err != nil {
				t.Fatal(err)
			}
			if estado, motivo, _, _ := bc.estado(t, id); estado != arqIlegivel || motivo != c.motivo {
				t.Errorf("documento = %s %q", estado, motivo)
			}
			if f.chamadas != 0 || bc.arq.disco.existe(bc.a.tenant.String(), id) {
				t.Errorf("chamadas = %d ou arquivo ficou no disco", f.chamadas)
			}
		})
	}
}

func TestMidia_SemChaveETranscricaoVazia(t *testing.T) {
	bc := novaBancada(t)
	for _, c := range []struct {
		f      *transcritorFalso
		motivo string
	}{
		{&transcritorFalso{err: transcricao.ErrSemChave}, motivoSemChave},
		{&transcritorFalso{texto: "  "}, motivoSemFala},
	} {
		id, _ := bc.subirMidia(t, "tom.wav", audioComTom(t))
		if err := bc.transcreverJob(t, NovoTranscrevedor(bc.arq, c.f, (&tetoFalso{}).teto()), id, 1); err != nil {
			t.Fatal(err)
		}
		if estado, motivo, _, _ := bc.estado(t, id); estado != arqIlegivel || motivo != c.motivo {
			t.Errorf("documento = %s %q, quero %q", estado, motivo, c.motivo)
		}
		if _, err := bc.pool.Exec(t.Context(), "DELETE FROM arquivos_minuta WHERE id = $1", id); err != nil { // o próximo caso reenvia o mesmo som
			t.Fatal(err)
		}
	}
}

// Provedor fora do ar: tenta de novo com o arquivo no disco; na última tentativa, ilegível com o motivo.
func TestMidia_ProvedorForaTentaDeNovo(t *testing.T) {
	bc := novaBancada(t)
	id, _ := bc.subirMidia(t, "tom.wav", audioComTom(t))
	w := NovoTranscrevedor(bc.arq, &transcritorFalso{err: transcricao.ErrIndisponivel}, (&tetoFalso{}).teto())
	if err := bc.transcreverJob(t, w, id, 1); !errors.Is(err, transcricao.ErrIndisponivel) {
		t.Fatalf("quero nova tentativa; veio %v", err)
	}
	if estado, _, _, _ := bc.estado(t, id); estado != arqExtraindo || !bc.arq.disco.existe(bc.a.tenant.String(), id) {
		t.Fatal("a primeira falha não pode encerrar o documento")
	}
	if err := bc.transcreverJob(t, w, id, 5); err != nil {
		t.Fatal(err)
	}
	if estado, motivo, _, _ := bc.estado(t, id); estado != arqIlegivel || motivo != motivoTranscricao {
		t.Errorf("documento = %s %q", estado, motivo)
	}
}

func TestMidia_TipoOutroTenantE401(t *testing.T) {
	bc := novaBancada(t)
	if st, _ := bc.enviarMidia(t, "a", bc.a.contato, "nota.mp3", []byte("não é áudio nenhum")); st != http.StatusUnprocessableEntity {
		t.Errorf("texto como mp3 = %d, quero 422", st)
	}
	if st, _ := bc.enviarMidia(t, "a", bc.a.contato, "falso.wav", []byte("RIFF\x00\x00\x00\x00WAVEquebrado")); st != http.StatusUnprocessableEntity {
		t.Errorf("wav quebrado = %d, quero 422", st)
	}
	if st, _ := bc.enviarMidia(t, "a", bc.b.contato, "tom.wav", audioComTom(t)); st != http.StatusNotFound {
		t.Errorf("contato do B = %d, quero 404", st)
	}
	if st, _ := bc.enviarMidia(t, "", bc.a.contato, "tom.wav", audioComTom(t)); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	if n := bc.contar(t); n != 0 {
		t.Errorf("%d documentos gravados nos recusados", n)
	}
}

func (bc bancada) contar(t *testing.T) int {
	t.Helper()
	var n int
	if err := bc.pool.QueryRow(t.Context(), "SELECT count(*) FROM arquivos_minuta WHERE tipo = 'processo' AND tenant_id IN ($1, $2)", bc.a.tenant, bc.b.tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// O texto transcrito sigiloso passa pela tarja como o do PDF (spec 019, item 15).
func TestMidia_TranscricaoSigilosaTarja(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	bc := bancada{pool: e.pool, arq: e.m.arquivos, a: e.a, b: e.b}
	quem := sessao.Identidade{TenantID: e.a.tenant, UsuarioID: e.a.usuario}
	tmp, err := bc.arq.disco.gravar(e.a.tenant.String(), bytes.NewReader(audioComTom(t)))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := bc.arq.guardarArquivo(t.Context(), e.m.fila, db.CriarArquivoParams{
		TenantID: quem.TenantID, ContatoID: e.a.contato, Tipo: tipoProcesso, NomeArquivo: "depoimento.wav", Mime: mimeWAV,
		Tamanho: tmp.tamanho, Sha256: tmp.soma, CriadoPor: quem.UsuarioID, Origem: pgtype.Text{String: origemAudio, Valid: true},
	}, tmp, nil)
	if err != nil {
		t.Fatal(err)
	}
	f := &transcritorFalso{texto: "A testemunha " + terceiro + " viu tudo."}
	if err := bc.transcreverJob(t, NovoTranscrevedor(bc.arq, f, (&tetoFalso{}).teto()), doc.ID.String(), 1); err != nil {
		t.Fatal(err)
	}
	if _, err := bc.arq.MarcarSigilo(t.Context(), Quem{TenantID: e.a.tenant, UsuarioID: e.a.usuario}, doc.ID, true); err != nil {
		t.Fatal(err)
	}
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c62", doc.ID)
	e.gerar(t, m.ID)
	for i, p := range e.falso.Pedidos() {
		if strings.Contains(p.Volatil+p.Estavel+p.Mensagens[0].Texto, terceiro) {
			t.Errorf("pedido %d à IA com o nome do terceiro", i)
		}
	}
}
