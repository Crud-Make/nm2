package minutas

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// envioProcesso: o PDF do processo, até 100 MB (spec 019).
var envioProcesso = envioArquivo{maximo: 100 << 20, aceitos: []string{mimePDF}, rotulo: "PDF"}

// listarDocumentos é o GET /v1/contatos/{id}/documentos-minuta.
func (a *Arquivos) listarDocumentos(w http.ResponseWriter, r *http.Request) {
	tenant, contatoID, ok := a.contatoDaRota(w, r)
	if !ok {
		return
	}
	linhas, err := db.New(a.pool).ListarDocumentosContato(r.Context(), db.ListarDocumentosContatoParams{TenantID: tenant, ContatoID: contatoID})
	if err != nil {
		erroInternoArquivo(w, r, "listar documentos", err)
		return
	}
	itens := make([]arquivoJSON, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, paraJSON(db.ArquivoMinuta{
			ID: l.ID, ContatoID: contatoID, Tipo: tipoProcesso, NomeArquivo: l.NomeArquivo, Mime: l.Mime,
			Tamanho: l.Tamanho, Paginas: l.Paginas, Estado: l.Estado, Motivo: l.Motivo, Sigiloso: l.Sigiloso, CriadoEm: l.CriadoEm,
		}))
	}
	escreverJSONArquivos(w, http.StatusOK, map[string]any{"itens": itens})
}

// enviarDocumento é o POST /v1/contatos/{id}/documentos-minuta; o contato vem antes do corpo de 100 MB.
func (a *Arquivos) enviarDocumento(fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, contatoID, ok := a.contatoDaRota(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		rec, ok := a.receberArquivo(w, r, quem.TenantID.String(), envioProcesso)
		if !ok {
			return
		}
		arq, err := a.guardarArquivo(r.Context(), fila, db.CriarArquivoParams{
			TenantID: quem.TenantID, ContatoID: contatoID, Tipo: tipoProcesso, NomeArquivo: rec.nome, Mime: rec.mime,
			Tamanho: rec.temp.tamanho, Sha256: rec.temp.soma, CriadoPor: quem.UsuarioID,
		}, rec.temp, nil)
		if errors.Is(err, errContatoAlheio) {
			sessao.Problema(w, http.StatusNotFound, "contato nao encontrado")
			return
		}
		if err != nil {
			erroInternoArquivo(w, r, "guardar documento", err)
			return
		}
		escreverJSONArquivos(w, http.StatusCreated, paraJSON(arq))
	}
}

// contatoDaRota: contato de outro tenant é 404, nunca 403.
func (a *Arquivos) contatoDaRota(w http.ResponseWriter, r *http.Request) (pgtype.UUID, pgtype.UUID, bool) {
	tenant, _ := sessao.TenantID(r.Context())
	id, ok := idDoCaminho(w, r)
	if !ok {
		return tenant, id, false
	}
	nomes, err := contato.Nomes(r.Context(), a.pool, tenant, []pgtype.UUID{id})
	if err != nil {
		erroInternoArquivo(w, r, "buscar contato", err)
		return tenant, id, false
	}
	if _, existe := nomes[id]; !existe {
		sessao.Problema(w, http.StatusNotFound, "contato nao encontrado")
		return tenant, id, false
	}
	return tenant, id, true
}
