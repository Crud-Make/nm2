package calculo

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpo-max do contrato por rota (spec 035).
const (
	corpoMaxPrazo     = 4096
	corpoMaxAtrasados = 1024
)

// Rotas entrega as rotas dos cálculos (spec 035, parte 1), com sessão, papel e limite por sessão.
func Rotas(v sessao.Validador, pool *pgxpool.Pool) []rota.Rota {
	proteger := func(maximo int64, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return limitarCorpo(maximo, sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h))
	}
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/calculos/prazo", Handler: proteger(corpoMaxPrazo, 60, prazoHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/calculos/atrasados-previdenciarios", Handler: proteger(corpoMaxAtrasados, 60, atrasadosHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/calculos/indices", Handler: proteger(0, 120, indicesHTTP(pool))},
	}
}

// limitarCorpo recusa com 413 antes da sessão; o corpo sem Content-Length para na leitura.
func limitarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maximo)
		h(w, r)
	}
}

// lerCorpo decodifica o JSON recusando campo fora do contrato; responde 413 ou 400 e devolve false.
func lerCorpo(w http.ResponseWriter, r *http.Request, destino any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return false
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "JSON inválido")
		return false
	}
	return true
}

// responderErro traduz o erro do cálculo: campo e índice faltando em 422, tabela vazia em 503, o resto 500.
func responderErro(w http.ResponseWriter, r *http.Request, err error) {
	if c, ok := errors.AsType[*ErroDeCampo](err); ok {
		responderCom(w, http.StatusUnprocessableEntity, "application/problem+json",
			map[string]any{"status": http.StatusUnprocessableEntity, "title": "Dado inválido", "detail": c.Motivo, "campo": c.Campo})
		return
	}
	if f, ok := errors.AsType[*ErroDeIndices](err); ok {
		responderCom(w, http.StatusUnprocessableEntity, "application/problem+json", map[string]any{"status": http.StatusUnprocessableEntity,
			"title": "Índices faltando", "detail": "importe os meses que faltam antes de calcular", "faltando": f.Faltando})
		return
	}
	if errors.Is(err, ErrSemIndices) {
		sessao.Problema(w, http.StatusServiceUnavailable, "índices ainda não importados")
		return
	}
	slog.ErrorContext(r.Context(), "calculo: falha", "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}

func responderCom(w http.ResponseWriter, status int, tipo string, corpo any) {
	w.Header().Set("Content-Type", tipo)
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("calculo: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// dataDoCampo lê AAAA-MM-DD; vazio volta zero (a validação diz se é obrigatório).
func dataDoCampo(campo, valor string) (time.Time, error) {
	if valor == "" {
		return time.Time{}, nil
	}
	d, err := time.Parse(time.DateOnly, valor)
	if err != nil {
		return time.Time{}, &ErroDeCampo{Campo: campo, Motivo: "data em AAAA-MM-DD"}
	}
	return d, nil
}
