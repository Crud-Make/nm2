package minutas

import (
	"errors"
	"fmt"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// envioModelo: peça antiga em .docx ou PDF até 20 MB (spec 019).
var envioModelo = envioArquivo{maximo: 20 << 20, aceitos: []string{mimeDOCX, mimePDF}, rotulo: ".docx ou PDF"}

// modeloJSON é o schema ModeloPeca do contrato.
type modeloJSON struct {
	ID       string      `json:"id"`
	Nome     string      `json:"nome"`
	Arquivo  arquivoJSON `json:"arquivo"`
	CriadoEm time.Time   `json:"criadoEm"`
}

// listarModelos é o GET /v1/modelos-peca: só os ativos.
func (a *Arquivos) listarModelos(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	linhas, err := db.New(a.pool).ListarModelos(r.Context(), tenant)
	if err != nil {
		erroInternoArquivo(w, r, "listar modelos", err)
		return
	}
	itens := make([]modeloJSON, 0, len(linhas))
	for _, l := range linhas {
		arq := db.ArquivoMinuta{ID: l.ArquivoID, Tipo: tipoModelo, NomeArquivo: l.NomeArquivo, Mime: l.Mime, Tamanho: l.Tamanho, Paginas: l.Paginas, Estado: l.Estado, Motivo: l.Motivo, CriadoEm: l.CriadoEm}
		itens = append(itens, modeloJSON{ID: l.ID.String(), Nome: l.Nome, Arquivo: paraJSON(arq), CriadoEm: l.CriadoEm.Time})
	}
	escreverJSONArquivos(w, http.StatusOK, map[string]any{"itens": itens})
}

// criarModelo é o POST /v1/modelos-peca (multipart: arquivo, nome).
func (a *Arquivos) criarModelo(fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		rec, ok := a.receberArquivo(w, r, quem.TenantID.String(), envioModelo)
		if !ok {
			return
		}
		nome := rec.campos["nome"]
		if nome == "" || utf8.RuneCountInString(nome) > 120 {
			a.disco.descartar(rec.temp)
			recusarArquivo(w, "Nome inválido", "o nome do modelo tem de 1 a 120 caracteres")
			return
		}
		var m db.ModelosPeca
		// Arquivo e modelo na mesma transação: nunca sobra arquivo de modelo sem o modelo.
		arq, err := a.guardarArquivo(r.Context(), fila, db.CriarArquivoParams{
			TenantID: quem.TenantID, Tipo: tipoModelo, NomeArquivo: rec.nome, Mime: rec.mime,
			Tamanho: rec.temp.tamanho, Sha256: rec.temp.soma, CriadoPor: quem.UsuarioID,
		}, rec.temp, func(q *db.Queries, arq db.ArquivoMinuta) error {
			var err error
			if m, err = q.CriarModelo(r.Context(), db.CriarModeloParams{TenantID: quem.TenantID, Nome: nome, ArquivoID: arq.ID}); err != nil {
				return fmt.Errorf("criar modelo: %w", err)
			}
			return nil
		})
		if err != nil {
			erroInternoArquivo(w, r, "guardar modelo", err)
			return
		}
		escreverJSONArquivos(w, http.StatusCreated, modeloJSON{ID: m.ID.String(), Nome: m.Nome, Arquivo: paraJSON(arq), CriadoEm: m.CriadoEm.Time})
	}
}

// desativarModelo é o DELETE /v1/modelos-peca/{id}; repetir dá 204 de novo, o de outro tenant 404.
func (a *Arquivos) desativarModelo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	q := db.New(a.pool)
	if _, err := q.DesativarModelo(r.Context(), db.DesativarModeloParams{TenantID: tenant, ID: id}); err != nil {
		erroInternoArquivo(w, r, "desativar modelo", err)
		return
	}
	if _, err := q.AcharModelo(r.Context(), db.AcharModeloParams{TenantID: tenant, ID: id}); err != nil {
		naoAchou(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// naoAchou: sem linha é 404; o resto, 500.
func naoAchou(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return
	}
	erroInternoArquivo(w, r, "buscar", err)
}
