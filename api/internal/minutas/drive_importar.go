package minutas

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/minutas/drive"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxDriveImportar é o x-limites do POST .../documentos-minuta/drive.
const corpoMaxDriveImportar = 1024

// Importar baixa o arquivo do Drive (fora de transação) e o guarda como documento do processo pelo caminho dos
// enviados: Google Docs e texto viram texto pronto, PDF segue para a extração.
func (d *Drive) Importar(ctx context.Context, fila *river.Client[pgx.Tx], quem sessao.Identidade, contato pgtype.UUID, arquivoID string) (db.ArquivoMinuta, error) {
	s, err := d.sessaoDrive(ctx, Quem{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID})
	if err != nil {
		return db.ArquivoMinuta{}, err
	}
	ctx2, cancelar := context.WithTimeout(ctx, prazoDrive)
	arq, corpo, err := s.Baixar(ctx2, arquivoID, envioProcesso.maximo)
	cancelar()
	if err != nil {
		return db.ArquivoMinuta{}, err
	}
	titulo := []rune(strings.TrimSpace(arq.Nome))
	doc := documentoPronto{contato: contato, titulo: string(titulo[:min(len(titulo), tituloMaximo)]), url: arq.Link}
	if doc.titulo == "" || temControle(doc.titulo) {
		return db.ArquivoMinuta{}, errTituloInvalido
	}
	if arq.Mime == drive.MimePDF {
		doc.origem = origemPDF
		t, err := d.a.disco.gravar(quem.TenantID.String(), bytes.NewReader(corpo))
		if err != nil {
			return db.ArquivoMinuta{}, err
		}
		return d.a.guardarArquivo(ctx, fila, paramsDocumento(quem, doc, mimePDF, t), t, nil)
	}
	doc.origem, doc.texto = origemTexto, strings.TrimPrefix(string(corpo), "\ufeff") // o export do Docs vem com BOM
	if !utf8.ValidString(doc.texto) || strings.TrimSpace(doc.texto) == "" || strings.ContainsRune(doc.texto, 0) {
		return db.ArquivoMinuta{}, errTextoVazio
	}
	if utf8.RuneCountInString(doc.texto) > textoMaximo {
		return db.ArquivoMinuta{}, errTextoForaDoTamanho
	}
	return d.a.guardarTextoPronto(ctx, quem, doc)
}

// importarDrive é o POST /v1/contatos/{id}/documentos-minuta/drive.
func (d *Drive) importarDrive(fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, contatoID, ok := d.a.contatoDaRota(w, r)
		if !ok {
			return
		}
		var c struct {
			ArquivoID string `json:"arquivoId"`
		}
		if !lerJSONEstrito(w, r, &c) {
			return
		}
		if c.ArquivoID == "" || len(c.ArquivoID) > 200 {
			sessao.Problema(w, http.StatusUnprocessableEntity, "arquivoId obrigatorio")
			return
		}
		arq, err := d.Importar(r.Context(), fila, identidade(r), contatoID, c.ArquivoID)
		switch {
		case err == nil, errors.Is(err, errContatoAlheio):
			responderDocumento(w, r, arq, err)
		case errors.Is(err, errTextoVazio):
			recusarArquivo(w, "Arquivo sem texto", "o arquivo do Drive não tem texto")
		case errors.Is(err, errTextoForaDoTamanho):
			recusarArquivo(w, "Texto grande demais", "o texto passa de 600 mil caracteres")
		case errors.Is(err, errTituloInvalido):
			recusarArquivo(w, "Nome inválido", "o nome do arquivo tem caractere de controle")
		default:
			responderDrive(w, r, "importar do drive", err)
		}
	}
}

// listarDrive é o GET /v1/minutas/drive/arquivos?busca=.
func (d *Drive) listarDrive(w http.ResponseWriter, r *http.Request) {
	busca := r.URL.Query().Get("busca")
	if utf8.RuneCountInString(busca) > 200 {
		sessao.Problema(w, http.StatusUnprocessableEntity, "busca longa demais")
		return
	}
	s, err := d.sessaoDrive(r.Context(), quemDe(r))
	if err != nil {
		responderDrive(w, r, "listar drive", err)
		return
	}
	ctx, cancelar := context.WithTimeout(r.Context(), prazoDrive)
	defer cancelar()
	itens, err := s.Listar(ctx, busca)
	if err != nil {
		responderDrive(w, r, "listar drive", err)
		return
	}
	saida := make([]map[string]string, 0, len(itens))
	for _, a := range itens {
		saida = append(saida, map[string]string{"id": a.ID, "nome": a.Nome, "mime": a.Mime, "modificadoEm": a.Modificado, "link": a.Link})
	}
	escreverJSONArquivos(w, http.StatusOK, map[string]any{"itens": saida})
}
