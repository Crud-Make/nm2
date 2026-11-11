package marketing

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMax é o corpo-max das escritas no contrato.
const corpoMax = 4096

// errCorpoGrande vira 413: corpo sem Content-Length que passou do limite na leitura.
var errCorpoGrande = errors.New("corpo grande demais")

// Rotas entrega a origem, as indicações (spec 037-A) e os conteúdos de marketing (037-B), com sessão, papel e o limite por sessão do contrato.
func Rotas(v sessao.Validador, b Transacional) []rota.Rota {
	proteger := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), h)
	}
	escrita := func(h http.HandlerFunc) http.HandlerFunc { return limitarCorpo(proteger(h)) }
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/conteudos-marketing", Handler: proteger(listarHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/conteudos-marketing", Handler: escrita(anotarHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/conteudos-marketing/{id}", Handler: escrita(editarHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/conteudos-marketing/{id}/conferir", Handler: escrita(conferirHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/marketing/origem", Handler: proteger(origemHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/marketing/indicadores", Handler: proteger(indicadoresHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/indicacoes", Handler: proteger(listarIndicacoesHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/indicacoes", Handler: escrita(registrarIndicacaoHTTP(b))},
	}
}

// limitarCorpo recusa com 413 o corpo grande antes da sessão; o sem Content-Length para na leitura (lerCorpo).
func limitarCorpo(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMax {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, corpoMax)
		h(w, r)
	}
}

// lerCorpo decodifica o JSON recusando campo fora do contrato (cenário 15: não há preço nem oferta).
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
	sessao.Problema(w, http.StatusBadRequest, "Dados do conteúdo inválidos")
}

// conteudoDoCaminho lê o {id} e confere que o conteúdo é do tenant antes de ler o corpo: o do B é 404, nunca 400.
func conteudoDoCaminho(w http.ResponseWriter, r *http.Request, b Banco) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		return id, false
	}
	tenant, _ := sessao.TenantID(r.Context())
	if _, err := buscar(r.Context(), b, tenant, id); err != nil {
		falhar(w, r, "ver conteúdo", err)
		return id, false
	}
	return id, true
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("marketing: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar responde ao erro do caso de uso: 404, 409, 422 de regra e 500 sem detalhe no resto.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	if e, ok := errors.AsType[*ErrRegra](err); ok {
		sessao.Problema(w, http.StatusUnprocessableEntity, e.Titulo)
		return
	}
	switch {
	case errors.Is(err, ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
	case errors.Is(err, ErrJaIndicado):
		sessao.Problema(w, http.StatusConflict, tituloJaIndicado)
	case errors.Is(err, ErrMudouAntes):
		sessao.Problema(w, http.StatusConflict, "O conteúdo mudou; recarregue e tente de novo")
	default:
		slog.ErrorContext(r.Context(), "marketing: "+onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}
