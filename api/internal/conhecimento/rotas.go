package conhecimento

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Corpos máximos do x-limites do contrato.
const (
	corpoTexto  = 1 << 20
	corpoBusca  = 4096
	corpoAgente = 32768
	// maxFontesAgente cobre o acervo do ClickUp (251 arquivos) com folga.
	maxFontesAgente = 500
)

// Rotas devolve as rotas de /v1/conhecimento e dos materiais do agente com os limites do contrato.
func (s *Servico) Rotas(v sessao.Validador) []rota.Rota {
	p := func(papel sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, papel, limite.Novo(porMinuto, time.Minute), h)
	}
	// Fontes e busca expõem trechos internos (podem ter dado sensível): só gestor e admin, nunca atendente.
	adm, at, gest := sessao.Admin, sessao.Atendente, sessao.Gestor
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/conhecimento/fontes", Handler: p(gest, 120, s.listarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/conhecimento/fontes", Handler: cortarCorpo(corpoTexto, p(adm, 30, s.criarHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/conhecimento/fontes/arquivo", Handler: cortarCorpoCom(arquivoMaximo, "O arquivo passa de 200 MB", p(adm, 30, s.enviarHTTP))},
		{Metodo: http.MethodPatch, Caminho: "/v1/conhecimento/fontes/{id}", Handler: cortarCorpo(corpoTexto, p(adm, 30, s.editarHTTP))},
		{Metodo: http.MethodDelete, Caminho: "/v1/conhecimento/fontes/{id}", Handler: p(adm, 30, s.arquivarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/conhecimento/fontes/{id}/reindexar", Handler: p(adm, 10, s.reindexarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/conhecimento/busca", Handler: cortarCorpo(corpoBusca, p(gest, 12, s.buscarHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/agentes/{papel}/fontes-conhecimento", Handler: p(at, 120, s.fontesDoAgenteHTTP)},
		{Metodo: http.MethodPut, Caminho: "/v1/agentes/{papel}/fontes-conhecimento", Handler: cortarCorpo(corpoAgente, p(adm, 30, s.definirFontesHTTP))},
	}
}

// cortarCorpo recusa com 413 pelo Content-Length antes da sessão; o MaxBytesReader cobre o corpo sem tamanho.
func cortarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return cortarCorpoCom(maximo, "corpo grande demais", h)
}

// cortarCorpoCom é o cortarCorpo com o título que a tela mostra.
func cortarCorpoCom(maximo int64, titulo string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, titulo)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maximo)
		h(w, r)
	}
}
