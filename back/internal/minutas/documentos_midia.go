package minutas

import (
	"net/http"
	"path/filepath"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Origens do áudio e do vídeo do processo (spec 056-C2).
const (
	origemAudio = "audio"
	origemVideo = "video"
)

// envioMidia: áudio ou vídeo do processo, até 1 GB (x-limites do contrato).
var envioMidia = envioArquivo{
	maximo:  1 << 30,
	aceitos: []string{mimeMP3, mimeM4A, mimeOGG, mimeWAV, mimeWEBA, mimeMOV},
	rotulo:  "áudio ou vídeo (mp3, m4a, mp4, ogg, opus, wav, webm ou mov)",
}

// comoVideo é o mime do arquivo que o ffprobe achou com trilha de imagem.
var comoVideo = map[string]string{mimeM4A: mimeMP4, mimeWEBA: mimeWEBM, mimeMOV: mimeMOV}

// enviarMidia é o POST /v1/contatos/{id}/documentos-minuta/midia: grava em extraindo e enfileira a transcrição.
func (a *Arquivos) enviarMidia(fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, contatoID, ok := a.contatoDaRota(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		rec, ok := a.receberArquivo(w, r, quem.TenantID.String(), envioMidia)
		if !ok {
			return
		}
		titulo := rec.campos["titulo"]
		if utf8.RuneCountInString(titulo) > tituloMaximo || temControle(titulo) {
			a.disco.descartar(rec.temp)
			recusarArquivo(w, "Título inválido", "o título tem até 160 caracteres")
			return
		}
		s, err := sondar(r.Context(), filepath.Join(a.disco.raiz.Name(), rec.temp.pasta, rec.temp.nome))
		if err != nil {
			a.disco.descartar(rec.temp)
			recusarArquivo(w, "Tipo de arquivo não aceito", "envie "+envioMidia.rotulo)
			return
		}
		origem, mime := origemAudio, rec.mime
		if v, existe := comoVideo[mime]; existe && s.video {
			origem, mime = origemVideo, v
		}
		arq, err := a.guardarArquivo(r.Context(), fila, db.CriarArquivoParams{
			TenantID: quem.TenantID, ContatoID: contatoID, Tipo: tipoProcesso, NomeArquivo: rec.nome, Mime: mime,
			Tamanho: rec.temp.tamanho, Sha256: rec.temp.soma, CriadoPor: quem.UsuarioID,
			Origem: pgtype.Text{String: origem, Valid: true}, Titulo: pgtype.Text{String: titulo, Valid: titulo != ""},
		}, rec.temp, nil)
		responderDocumento(w, r, arq, err)
	}
}
