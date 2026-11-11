package minutas

import (
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// envioBiblioteca: documento ou peça pronta em PDF ou .docx, até 100 MB (contrato).
var envioBiblioteca = envioArquivo{maximo: 100 << 20, aceitos: []string{mimePDF, mimeDOCX}, rotulo: "PDF ou .docx"}

// enviarDocumentoBiblioteca é o POST /v1/biblioteca/documentos: o arquivo nasce tipo biblioteca, sem contato, e o
// texto sai em segundo plano pela mesma extração do processo (texto escondido inclusive).
func (a *Arquivos) enviarDocumentoBiblioteca(fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		rec, ok := a.receberArquivo(w, r, quem.TenantID.String(), envioBiblioteca)
		if !ok {
			return
		}
		arq, err := a.guardarArquivo(r.Context(), fila, db.CriarArquivoParams{
			TenantID: quem.TenantID, Tipo: tipoBiblioteca, NomeArquivo: rec.nome, Mime: rec.mime,
			Tamanho: rec.temp.tamanho, Sha256: rec.temp.soma, CriadoPor: quem.UsuarioID,
		}, rec.temp, nil)
		if err != nil {
			erroInternoArquivo(w, r, "guardar documento da biblioteca", err)
			return
		}
		escreverJSONArquivos(w, http.StatusCreated, paraJSON(arq))
	}
}
