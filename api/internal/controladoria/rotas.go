package controladoria

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxCriar é o corpo-max do POST /v1/clientes no contrato.
const corpoMaxCriar = 4096

// errCorpoGrande vira 413: corpo sem Content-Length que passou do limite na leitura.
var errCorpoGrande = errors.New("corpo grande demais")

// Rotas entrega a carteira, a pasta e os modelos do barema da Controladoria (spec 031-A, 031-B e 031-C) e o barema de cada pasta, protegida por sessão, papel e limite por sessão.
func Rotas(v sessao.Validador, b Transacional, nomes Nomes) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	gestor := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc { // trava de processamento do cliente
		return sessao.Proteger(v, sessao.Gestor, limite.Novo(porMinuto, time.Minute), h)
	}
	admin := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc { // Gerenciar Baremas só admin (cenário 24)
		return sessao.Proteger(v, sessao.Admin, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/clientes", Handler: proteger(120, listarHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clientes", Handler: limitarCorpo(corpoMaxCriar, proteger(60, criarHTTP(b, nomes)))},
		{Metodo: http.MethodGet, Caminho: "/v1/clientes/resumo", Handler: proteger(120, resumoHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clientes/{id}", Handler: proteger(120, verHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clientes/{id}", Handler: limitarCorpo(corpoMaxEditar, proteger(120, editarHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clientes/{id}", Handler: proteger(60, arquivarHTTP(b))},
		{Metodo: http.MethodPut, Caminho: "/v1/clientes/{id}/processamento", Handler: limitarCorpo(256, gestor(30, processamentoHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clientes/{id}/definitivo", Handler: admin(10, apagarHTTP(b))},
		{Metodo: http.MethodPut, Caminho: "/v1/clientes/{id}/contatos/{contatoId}", Handler: proteger(60, ligarContatoHTTP(b))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clientes/{id}/contatos/{contatoId}", Handler: proteger(60, desligarContatoHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clientes/{id}/atividade", Handler: proteger(120, atividadeHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clientes/{id}/barema", Handler: proteger(120, verBaremaHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clientes/{id}/barema", Handler: limitarCorpo(corpoMaxBarema, proteger(60, atribuirBaremaHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/itens-barema/{id}", Handler: limitarCorpo(corpoMaxBarema, proteger(120, marcarItemHTTP(b)))},
		{Metodo: http.MethodGet, Caminho: "/v1/grupos-clientes", Handler: proteger(120, listarGruposHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/grupos-clientes", Handler: limitarCorpo(corpoMaxGrupo, proteger(60, criarGrupoHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/grupos-clientes/{id}", Handler: limitarCorpo(corpoMaxGrupo, proteger(60, renomearGrupoHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/grupos-clientes/{id}", Handler: admin(30, apagarGrupoHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/modelos-barema", Handler: proteger(120, listarModelosHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/modelos-barema", Handler: limitarCorpo(corpoMaxModelo, admin(30, criarModeloHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/modelos-barema/{id}", Handler: limitarCorpo(corpoMaxModelo, admin(30, editarModeloHTTP(b)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/modelos-barema/{id}", Handler: admin(30, apagarModeloHTTP(b))},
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
func recusarCorpo(w http.ResponseWriter, err error, titulo string) {
	if errors.Is(err, errCorpoGrande) {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	sessao.Problema(w, http.StatusBadRequest, titulo)
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("controladoria: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar loga o erro interno e responde 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "controladoria: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
