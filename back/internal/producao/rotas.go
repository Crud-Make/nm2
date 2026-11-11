package producao

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpo-max do contrato por rota (spec 034-A).
const (
	corpoMaxTexto = 262144
	corpoMaxGerar = 1024
)

// Rotas entrega a Produção Jurídica (spec 034-A), protegida por sessão, papel e limite por sessão.
func Rotas(v sessao.Validador, pool *pgxpool.Pool, nomes Nomes) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	escrever := func(maximo int64, h http.HandlerFunc) http.HandlerFunc {
		return limitarCorpo(maximo, proteger(30, h))
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/modelos-producao", Handler: proteger(120, listarModelosHTTP(pool))},
		{Metodo: http.MethodPost, Caminho: "/v1/modelos-producao", Handler: escrever(corpoMaxTexto, criarModeloHTTP(pool, nomes))},
		{Metodo: http.MethodGet, Caminho: "/v1/modelos-producao/marcadores", Handler: proteger(120, marcadoresHTTP)},
		{Metodo: http.MethodPatch, Caminho: "/v1/modelos-producao/{id}", Handler: escrever(corpoMaxTexto, editarModeloHTTP(pool, nomes))},
		{Metodo: http.MethodDelete, Caminho: "/v1/modelos-producao/{id}", Handler: proteger(30, apagarModeloHTTP(pool))},
		{Metodo: http.MethodPut, Caminho: "/v1/modelos-producao/{id}/favorito", Handler: proteger(30, favoritarHTTP(pool))},
		{Metodo: http.MethodDelete, Caminho: "/v1/modelos-producao/{id}/favorito", Handler: proteger(30, desfavoritarHTTP(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/documentos-producao", Handler: proteger(120, listarDocumentosHTTP(pool))},
		{Metodo: http.MethodPost, Caminho: "/v1/documentos-producao", Handler: escrever(corpoMaxGerar, gerarDocumentoHTTP(pool, nomes))},
		{Metodo: http.MethodGet, Caminho: "/v1/documentos-producao/{id}", Handler: proteger(120, verDocumentoHTTP(pool))},
		{Metodo: http.MethodPut, Caminho: "/v1/documentos-producao/{id}", Handler: escrever(corpoMaxTexto, salvarDocumentoHTTP(pool))},
		{Metodo: http.MethodDelete, Caminho: "/v1/documentos-producao/{id}", Handler: proteger(30, apagarDocumentoHTTP(pool))},
	}
}

func marcadoresHTTP(w http.ResponseWriter, _ *http.Request) {
	responder(w, http.StatusOK, map[string]any{"itens": Marcadores})
}
