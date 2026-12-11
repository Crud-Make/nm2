package minutas

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Rotas devolve modelos de peça, documentos do processo e timbrado com os limites do x-limites;
// a fila só insere o job de extração na transação do upload.
func (a *Arquivos) Rotas(v sessao.Validador, fila *river.Client[pgx.Tx]) []rota.Rota {
	ler := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), h)
	}
	escrever := func(p sessao.Papel, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, p, limite.Novo(30, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/modelos-peca", Handler: ler(a.listarModelos)},
		{Metodo: http.MethodPost, Caminho: "/v1/modelos-peca", Handler: cortarCorpo(envioModelo.maximo, escrever(sessao.Atendente, a.criarModelo(fila)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/modelos-peca/{id}", Handler: escrever(sessao.Atendente, a.desativarModelo)},
		{Metodo: http.MethodPatch, Caminho: "/v1/modelos-peca/{id}", Handler: limitarCorpo(corpoMaxOrientar, escrever(sessao.Atendente, a.orientarModelo))},
		{Metodo: http.MethodGet, Caminho: "/v1/estilo", Handler: ler(a.verEstilo)},
		{Metodo: http.MethodPost, Caminho: "/v1/estilo", Handler: cortarCorpo(envioEstilo.maximo, escrever(sessao.Atendente, a.enviarEstilo(fila)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/estilo/{id}", Handler: escrever(sessao.Atendente, a.tirarEstilo)},
		{Metodo: http.MethodGet, Caminho: "/v1/contatos/{id}/documentos-minuta", Handler: ler(a.listarDocumentos)},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/documentos-minuta", Handler: cortarCorpo(envioProcesso.maximo, escrever(sessao.Atendente, a.enviarDocumento(fila)))},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/documentos-minuta/texto", Handler: limitarCorpo(corpoMaxTexto, escrever(sessao.Atendente, a.colarTexto))},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/documentos-minuta/link", Handler: limitarCorpo(corpoMaxLink, sessao.Proteger(v, sessao.Atendente, limite.Novo(5, time.Minute), a.baixarLinkHTTP(fila)))},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/documentos-minuta/midia", Handler: cortarCorpo(envioMidia.maximo, sessao.Proteger(v, sessao.Atendente, limite.Novo(5, time.Minute), a.enviarMidia(fila)))},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/documentos-minuta/print", Handler: cortarCorpo(envioPrint.maximo, sessao.Proteger(v, sessao.Atendente, limite.Novo(20, time.Minute), a.enviarPrint(fila)))},
		{Metodo: http.MethodGet, Caminho: "/v1/documentos-minuta/{id}/imagem", Handler: ler(a.verImagem)},
		{Metodo: http.MethodPatch, Caminho: "/v1/documentos-minuta/{id}", Handler: limitarCorpo(corpoMaxSigilo, escrever(sessao.Atendente, a.marcarSigilo))},
		{Metodo: http.MethodGet, Caminho: "/v1/timbrado", Handler: ler(a.verTimbrado)},
		{Metodo: http.MethodPut, Caminho: "/v1/timbrado", Handler: cortarCorpo(envioTimbrado.maximo, escrever(sessao.Admin, a.trocarTimbrado))},
	}
}

// cortarCorpo recusa com 413 pelo Content-Length antes da sessão; o MaxBytesReader do upload cobre o corpo sem tamanho.
func cortarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "arquivo grande demais")
			return
		}
		h(w, r)
	}
}
