package whatsapp

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const corpoMaxCriarTemplate = 8192

// Rotas devolve as rotas de templates (spec 009); o x-limites de cada uma está no contrato.
func (t *Templates) Rotas(v sessao.Validador) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/templates", Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(60, time.Minute), t.listarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/templates", Handler: limitarCorpo(corpoMaxCriarTemplate, sessao.Proteger(v, sessao.Admin, limite.Novo(10, time.Minute), t.criarHTTP))},
		{Metodo: http.MethodDelete, Caminho: "/v1/templates/{id}", Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(10, time.Minute), t.apagarHTTP)},
	}
}

// listarHTTP é o GET /v1/templates.
func (t *Templates) listarHTTP(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	itens, err := t.Listar(r.Context(), quem.TenantID)
	if err != nil {
		responderErro(w, r, err)
		return
	}
	escrever(w, http.StatusOK, "application/json", map[string]any{"itens": itens})
}

// criarHTTP é o POST /v1/templates.
func (t *Templates) criarHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Nome      string            `json:"nome"`
		Idioma    string            `json:"idioma"`
		Categoria string            `json:"categoria"`
		Texto     string            `json:"texto"`
		Exemplos  map[string]string `json:"exemplos"`
	}
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxCriarTemplate)).Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil || corpo.Texto == "" || utf8.RuneCountInString(corpo.Texto) > 1024 {
		sessao.Problema(w, http.StatusBadRequest, "nome, categoria e texto obrigatorios")
		return
	}
	if corpo.Idioma == "" {
		corpo.Idioma = "pt_BR"
	}
	quem, _ := sessao.Ler(r.Context())
	criado, err := t.Criar(r.Context(), quem.TenantID, NovoTemplate{
		Nome: corpo.Nome, Idioma: corpo.Idioma, Categoria: corpo.Categoria, Texto: corpo.Texto, Exemplos: corpo.Exemplos,
	})
	if err != nil {
		responderErro(w, r, err)
		return
	}
	escrever(w, http.StatusCreated, "application/json", criado)
}

// apagarHTTP é o DELETE /v1/templates/{id}.
func (t *Templates) apagarHTTP(w http.ResponseWriter, r *http.Request) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, "template nao encontrado")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	if err := t.Apagar(r.Context(), quem.TenantID, id); err != nil {
		responderErro(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// responderErro traduz os erros do módulo no contrato; o detalhe interno nunca sai.
func responderErro(w http.ResponseWriter, r *http.Request, err error) {
	if pedido, ok := errors.AsType[*ErroDoPedido](err); ok {
		problemaComDetalhe(w, http.StatusBadRequest, "Pedido inválido", pedido.Motivo)
		return
	}
	if recusa, ok := errors.AsType[*RecusaDaMeta](err); ok {
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "A Meta recusou o template", recusa.Motivo)
		return
	}
	switch {
	case errors.Is(err, ErrTemplateNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "template nao encontrado")
	case errors.Is(err, ErrMetaIndisponivel), errors.Is(err, ErrMetaIndisponivelNaCriacao), errors.Is(err, meta.ErrSemCredencial):
		slog.WarnContext(r.Context(), "templates: meta indisponível", "erro", err)
		sessao.Problema(w, http.StatusServiceUnavailable, "Meta indisponivel")
	default:
		slog.ErrorContext(r.Context(), "templates", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

func problemaComDetalhe(w http.ResponseWriter, status int, titulo, detalhe string) {
	escrever(w, status, "application/problem+json", map[string]any{"status": status, "title": titulo, "detail": detalhe})
}

func escrever(w http.ResponseWriter, status int, tipo string, corpo any) {
	w.Header().Set("Content-Type", tipo)
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("templates: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// limitarCorpo recusa com 413, antes da sessão, o corpo declarado acima do x-limites.
func limitarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}
