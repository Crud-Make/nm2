package minutas

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// arquivoJSON é o schema ArquivoMinuta do contrato; o texto extraído nunca sai na API.
type arquivoJSON struct {
	ID          string `json:"id"`
	ContatoID   string `json:"contatoId,omitempty"`
	Tipo        string `json:"tipo"`
	NomeArquivo string `json:"nomeArquivo"`
	Mime        string `json:"mime"`
	Tamanho     int64  `json:"tamanho"`
	Paginas     *int32 `json:"paginas,omitempty"`
	Estado      string `json:"estado"`
	Motivo      string `json:"motivo,omitempty"`
	Sigiloso    bool   `json:"sigiloso"`
	// TextoEscondido e TrechoEscondido: o PDF tinha texto invisível ou dirigido à IA (spec 056, item 24).
	TextoEscondido  bool      `json:"textoEscondido"`
	TrechoEscondido string    `json:"trechoEscondido,omitempty"`
	Origem          string    `json:"origem,omitempty"`
	Titulo          string    `json:"titulo,omitempty"`
	URL             string    `json:"url,omitempty"`
	DuracaoSeg      *int32    `json:"duracaoSeg,omitempty"`
	CriadoEm        time.Time `json:"criadoEm"`
}

// paraJSON: páginas só depois da extração; origem, título e url só no documento do processo.
func paraJSON(a db.ArquivoMinuta) arquivoJSON {
	j := arquivoJSON{
		ID: a.ID.String(), Tipo: a.Tipo, NomeArquivo: a.NomeArquivo, Mime: a.Mime, Tamanho: a.Tamanho,
		Estado: a.Estado, Motivo: a.Motivo, Sigiloso: a.Sigiloso, Origem: a.Origem.String, Titulo: a.Titulo.String,
		URL: a.Url.String, CriadoEm: a.CriadoEm.Time, TextoEscondido: a.TextoEscondido, TrechoEscondido: a.TrechoEscondido.String,
	}
	if a.ContatoID.Valid {
		j.ContatoID = a.ContatoID.String()
	}
	if a.Estado != arqExtraindo {
		j.Paginas = &a.Paginas
	}
	if a.DuracaoSeg.Valid {
		j.DuracaoSeg = &a.DuracaoSeg.Int32
	}
	return j
}

// idDoCaminho: id que não é uuid não existe, então 404 como o de outro tenant.
func idDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return id, false
	}
	return id, true
}

// escreverJSONArquivos responde o corpo em JSON.
func escreverJSONArquivos(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(corpo) // cliente que caiu não tem a quem avisar
}

// recusarArquivo responde 422 com o motivo que a tela mostra.
func recusarArquivo(w http.ResponseWriter, titulo, detalhe string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(w).Encode(map[string]any{"status": http.StatusUnprocessableEntity, "title": titulo, "detail": detalhe})
}

// erroInternoArquivo loga a causa e devolve 500 sem detalhe interno (Security Gate).
func erroInternoArquivo(w http.ResponseWriter, r *http.Request, acao string, err error) {
	slog.ErrorContext(r.Context(), "minutas: "+acao, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
