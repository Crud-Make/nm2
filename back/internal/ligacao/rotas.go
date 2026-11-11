package ligacao

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoEnvio é o corpo-max do contrato: 25 MB do áudio e folga para o envelope multipart.
const corpoEnvio = 26279936

// Rotas devolve as rotas do contrato da spec 050; todas a partir de atendente (item 12).
func (s *Servico) Rotas(v sessao.Validador) []rota.Rota {
	p := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/ligacoes", Handler: cortar(corpoEnvio, p(30, s.enviarHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/contatos/{id}/ligacoes", Handler: p(120, s.listarHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/ligacoes/{id}", Handler: p(120, s.verHTTP)},
		{Metodo: http.MethodDelete, Caminho: "/v1/ligacoes/{id}", Handler: p(30, s.apagarHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/ligacoes/{id}/audio", Handler: p(120, s.audioHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/ligacoes/{id}/reprocessar", Handler: p(30, s.reprocessarHTTP)},
	}
}

// cortar recusa com 413 pelo Content-Length; o MaxBytesReader cobre o corpo sem tamanho.
func cortar(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "O áudio é grande demais (limite de 25 MB).")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maximo)
		h(w, r)
	}
}
