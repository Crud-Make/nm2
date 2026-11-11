package recrutamento

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Corpos máximos do x-limites; a foto de 8 MB exatos ganha 64 KB de folga para o envelope multipart.
const (
	corpoCadastro = 8192
	corpoDecisao  = 1024
	corpoFoto     = fotoMaxima + 64<<10
)

// Rotas devolve as rotas do contrato da spec 048 (partes a, b e c).
func (s *Servico) Rotas(v sessao.Validador) []rota.Rota {
	p := func(papel sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, papel, limite.Novo(porMinuto, time.Minute), h)
	}
	at, adm := sessao.Atendente, sessao.Admin
	assinatura := func(s *Servico, r *http.Request, q sessao.Identidade, id pgtype.UUID, d string) (Detalhe, error) {
		return s.DecidirAssinatura(r.Context(), q, id, d)
	}
	candidato := func(s *Servico, r *http.Request, q sessao.Identidade, id pgtype.UUID, d string) (Detalhe, error) {
		return s.DecidirCandidato(r.Context(), q, id, d)
	}
	return append([]rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/candidatos", Handler: p(at, 120, s.listarHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/candidatos", Handler: cortar(corpoCadastro, p(at, 30, s.cadastrarHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/candidatos/{id}", Handler: p(at, 120, s.verHTTP)},
		{Metodo: http.MethodGet, Caminho: "/v1/candidatos/{id}/foto", Handler: p(at, 60, s.fotoHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/candidatos/{id}/assinatura", Handler: cortar(corpoDecisao, p(at, 30, s.decidirHTTP(assinatura)))},
		{Metodo: http.MethodPost, Caminho: "/v1/candidatos/{id}/decisao", Handler: cortar(corpoDecisao, p(adm, 30, s.decidirHTTP(candidato)))},
		{Metodo: http.MethodPost, Caminho: "/v1/candidatos/{id}/entrevistas", Handler: cortar(corpoAgendar, p(at, 30, s.agendarHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/entrevistas/{id}/convite", Handler: cortar(corpoConvite, p(at, 30, s.convidarHTTP))},
		{Metodo: http.MethodGet, Caminho: "/v1/publico/candidato/{token}", Handler: sessao.LimitarPorIP(limite.Novo(60, time.Minute), s.verPublicoHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/publico/candidato/{token}/foto", Handler: sessao.LimitarPorIP(limite.Novo(10, time.Hour), cortar(corpoFoto, s.enviarFotoHTTP))},
	}, s.rotasEntrevistaB(v)...)
}

// cortar recusa com 413 pelo Content-Length; o MaxBytesReader cobre o corpo sem tamanho.
func cortar(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maximo)
		h(w, r)
	}
}
