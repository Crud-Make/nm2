package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Spec 091, 2ª rodada: a prova no backend, sem o Caco. GET /v1/conhecimento/tarefas/{tarefa} (raio-X pelo tarefa_id)
// e GET /v1/conhecimento/validacao (validação com duplicidades e títulos), só do admin, com o x-limites do contrato.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return rotasConhecimentoValidacao(d.usuarios.Validador(), d.pool, d.m.base)
	})
}

// idDaTarefaNaRota é o pattern do {tarefa} no contrato.
var idDaTarefaNaRota = regexp.MustCompile(`^[0-9a-z]{7,12}$`)

const (
	prazoDaValidacao   = 60 * time.Second // o contrato: parcial quando o prazo de 60 s estoura
	arquivoMaximo      = 500
	tituloDadoInvalido = "dados invalidos"
)

func rotasConhecimentoValidacao(v sessao.Validador, pool *pgxpool.Pool, base *conhecimento.Servico) []rota.Rota {
	admin := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/conhecimento/tarefas/{tarefa}", Handler: admin(60, raioXDaTarefaHTTP(pool, base))},
		{Metodo: http.MethodGet, Caminho: "/v1/conhecimento/validacao", Handler: admin(6, validarAcervoHTTP(pool, base))},
	}
}

func raioXDaTarefaHTTP(pool *pgxpool.Pool, base *conhecimento.Servico) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tarefa := r.PathValue("tarefa")
		if !idDaTarefaNaRota.MatchString(tarefa) {
			sessao.Problema(w, http.StatusBadRequest, tituloDadoInvalido)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		x, err := raioXDaTarefa(r.Context(), pool, base, tenant, tarefa)
		if err != nil {
			slog.ErrorContext(r.Context(), "conhecimento: raio-x da tarefa", "erro", err)
			sessao.Problema(w, http.StatusInternalServerError, "erro interno")
			return
		}
		slog.InfoContext(r.Context(), "conhecimento: raio-x da tarefa", "trechos", len(x.Trechos), "fontes", x.Fontes,
			"mencoes", len(x.Mencoes), "problemas", len(x.Problemas), "noNM", x.TarefaNoNM != nil)
		responderAcervo(w, x)
	}
}

func validarAcervoHTTP(pool *pgxpool.Pool, base *conhecimento.Servico) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		arquivo := r.URL.Query().Get("arquivo")
		if utf8.RuneCountInString(arquivo) > arquivoMaximo {
			sessao.Problema(w, http.StatusBadRequest, tituloDadoInvalido)
			return
		}
		ctx, cancelar := context.WithTimeout(r.Context(), prazoDaValidacao)
		defer cancelar()
		tenant, _ := sessao.TenantID(r.Context())
		v, err := relatorioDeValidacao(ctx, pool, base, tenant, arquivo)
		if err != nil {
			slog.ErrorContext(r.Context(), "conhecimento: validar acervo", "erro", err)
			sessao.Problema(w, http.StatusInternalServerError, "erro interno")
			return
		}
		slog.InfoContext(r.Context(), "conhecimento: validar acervo", "fontes", v.FontesConferidas, "trechos", v.Trechos,
			"exemplos", len(v.Exemplos), "repetidos", v.Duplicidades.TrechosRepetidos, "titulosDiferentes", v.Titulos.Diferentes,
			"parcial", v.Parcial)
		responderAcervo(w, v)
	}
}

func responderAcervo(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v) // cliente que caiu não tem a quem avisar
}
