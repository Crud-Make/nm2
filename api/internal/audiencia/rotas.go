package audiencia

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpo-max das escritas no contrato.
const (
	corpoMaxCriar  = 4096
	corpoMaxEditar = 2048
	corpoMaxItem   = 1024
)

// errCorpoGrande vira 413: corpo sem Content-Length que passou do limite na leitura.
var errCorpoGrande = errors.New("corpo grande demais")

// Rotas entrega as audiências, o barema (spec 033-A) as testemunhas (033-B), o acordo e o pós (033-C), protegidas por sessão, papel e limite por sessão.
func Rotas(v sessao.Validador, pool *pgxpool.Pool) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/audiencias", Handler: proteger(120, listarHTTP(pool))},
		{Metodo: http.MethodPost, Caminho: "/v1/audiencias", Handler: limitarCorpo(corpoMaxCriar, proteger(60, criarHTTP(pool)))},
		{Metodo: http.MethodGet, Caminho: "/v1/audiencias/resumo", Handler: proteger(120, resumoHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/audiencias/numeros-do-mes", Handler: proteger(120, numerosDoMesHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/audiencias/{id}", Handler: proteger(120, verHTTP(pool))},
		{Metodo: http.MethodPatch, Caminho: "/v1/audiencias/{id}", Handler: limitarCorpo(corpoMaxEditar, proteger(60, editarHTTP(pool)))},
		{Metodo: http.MethodPost, Caminho: "/v1/audiencias/{id}/barema", Handler: limitarCorpo(corpoMaxItem, proteger(60, adicionarItemHTTP(pool)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/itens-barema-audiencia/{id}", Handler: limitarCorpo(corpoMaxEditar, proteger(120, editarItemHTTP(pool)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/itens-barema-audiencia/{id}", Handler: proteger(60, removerItemHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/audiencias/{id}/testemunhas", Handler: proteger(120, listarTestemunhasHTTP(pool))},
		{Metodo: http.MethodPost, Caminho: "/v1/audiencias/{id}/testemunhas", Handler: limitarCorpo(corpoMaxTestemunha, proteger(60, criarTestemunhaHTTP(pool)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/testemunhas/{id}", Handler: limitarCorpo(corpoMaxTestemunha, proteger(120, editarTestemunhaHTTP(pool)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/testemunhas/{id}", Handler: proteger(60, removerTestemunhaHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/testemunhas/{id}/contatos", Handler: proteger(120, listarContatosHTTP(pool))},
		{Metodo: http.MethodPut, Caminho: "/v1/audiencias/{id}/acordo", Handler: limitarCorpo(corpoMaxAcordo, proteger(60, salvarAcordoHTTP(pool)))},
		{Metodo: http.MethodPut, Caminho: "/v1/audiencias/{id}/pos-audiencia", Handler: limitarCorpo(corpoMaxAcordo, proteger(60, salvarPosAudienciaHTTP(pool)))},
		{Metodo: http.MethodPost, Caminho: "/v1/testemunhas/{id}/contatos", Handler: limitarCorpo(corpoMaxContato, proteger(60, registrarContatoHTTP(pool)))},
	}
}

// limitarCorpo recusa com 413 o corpo grande antes da sessão; o sem Content-Length para na leitura (lerCorpo).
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

// lerCorpo decodifica o JSON recusando campo fora do contrato (additionalProperties: false).
func lerCorpo(r *http.Request, destino any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		return errCorpoGrande
	}
	return err
}

// recusarCorpo responde 413 ao corpo que passou do limite e 400 ao resto.
func recusarCorpo(w http.ResponseWriter, err error) {
	if errors.Is(err, errCorpoGrande) {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	sessao.Problema(w, http.StatusBadRequest, "Dados da audiência inválidos")
}

// idDoCaminho lê o {id}; inválido é tratado como inexistente (404), com o título de quem chamou.
func idDoCaminho(w http.ResponseWriter, r *http.Request, titulo string) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, titulo)
		return id, false
	}
	return id, true
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("audiencia: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar loga o erro interno e responde 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "audiencia: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
