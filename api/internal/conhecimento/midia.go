package conhecimento

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
)

// Foto e áudio viram texto antes de indexar (Thiago, 13/12/2026: "faça aceitar foto e áudio no conhecimento").
const (
	tipoImagem = "imagem"
	tipoAudio  = "audio"
)

// LeitorDeMidia tira o texto da foto e do PDF escaneado (modelo com visão) e do áudio (transcrição); quem monta o
// servidor entrega. O tenant vai junto para o custo entrar no gasto de IA do mês; teto estourado devolve ErrTetoIA.
type LeitorDeMidia interface {
	LerImagem(ctx context.Context, tenant pgtype.UUID, mime string, dados []byte) (string, error)
	LerPDF(ctx context.Context, tenant pgtype.UUID, dados []byte) (string, error)
	Transcrever(ctx context.Context, tenant pgtype.UUID, nome string, dados []byte) (string, error)
}

// LigarMidia entrega o leitor de foto e áudio; sem ele, foto e áudio falham com motivo.
func (s *Servico) LigarMidia(l LeitorDeMidia) { s.midia = l }

// Imagens que o modelo lê (ia.ImagemAceita); HEIC fica de fora.
var mimesImagem = map[string]bool{"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true}

// mimeDaMidia reconhece foto e áudio pelos bytes. Áudio: formatos que o Whisper aceita
// (https://platform.openai.com/docs/guides/speech-to-text: mp3, mp4, m4a, wav, webm, ogg, flac).
func mimeDaMidia(dados []byte) (tipo, mime string) {
	if m := http.DetectContentType(dados); mimesImagem[m] {
		return tipoImagem, m
	}
	switch {
	case bytes.HasPrefix(dados, []byte("ID3")) || len(dados) > 1 && dados[0] == 0xFF && dados[1]&0xE0 == 0xE0:
		return tipoAudio, "audio/mpeg"
	case bytes.HasPrefix(dados, []byte("OggS")):
		return tipoAudio, "audio/ogg"
	case bytes.HasPrefix(dados, []byte("fLaC")):
		return tipoAudio, "audio/flac"
	case len(dados) > 12 && bytes.HasPrefix(dados, []byte("RIFF")) && string(dados[8:12]) == "WAVE":
		return tipoAudio, "audio/wav"
	case len(dados) > 8 && string(dados[4:8]) == "ftyp" && !ehVideo(dados):
		return tipoAudio, "audio/mp4"
	case bytes.HasPrefix(dados, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return tipoAudio, "audio/webm"
	}
	return "", ""
}

func mimeDaMidiaTipo(dados []byte) string { t, _ := mimeDaMidia(dados); return t }

// textoDaMidia pede ao leitor o texto da foto ou do áudio; o áudio acima do limite da transcrição nem é carregado.
func (s *Servico) textoDaMidia(ctx context.Context, tenant pgtype.UUID, tipo, mime, nome string, c *io.SectionReader) (string, error) {
	if s.midia == nil {
		return "", &recusaArquivo{detalhe: "Leitura de foto e áudio não está ligada neste servidor."}
	}
	if tipo == tipoImagem {
		mime, dados, err := reduzirImagem(mime, c)
		if err != nil {
			return "", err
		}
		return s.midia.LerImagem(ctx, tenant, mime, dados)
	}
	dados, err := lerAte(c, transcricao.AudioMaximo)
	if errors.Is(err, midia.ErrArquivoGrande) {
		return "", &semTextoPorque{detalhe: "Áudio acima de 25 MB: a transcrição não aceita. Divida o áudio e envie as partes."}
	}
	if err != nil {
		return "", err
	}
	return s.midia.Transcrever(ctx, tenant, nome, dados)
}
