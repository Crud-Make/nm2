package tarefa

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Títulos das recusas do resumo do painel.
const (
	tituloResumoIndisponivel = "Resumo indisponível: a IA não está configurada ou não respondeu"
	tituloResumoCedo         = "O resumo deste painel foi gerado há pouco; tente de novo em alguns minutos"
)

// RotasClickNMPaineisResumo entrega o resumo de IA do painel (spec 055-I).
func RotasClickNMPaineisResumo(v sessao.Validador, b Transacional, d Donos, r ResumoIA) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	caminho := "/v1/clicknm/visualizacoes/{id}/resumo"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: caminho, Handler: proteger(120, lerResumoPainelHTTP(b, d))},
		{Metodo: http.MethodPost, Caminho: caminho, Handler: proteger(10, gerarResumoPainelHTTP(b, d, r))},
	}
}

func lerResumoPainelHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		res, err := LerResumoPainel(r.Context(), b, d, quem, id)
		if err == nil && res == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		responderOuFalhar(w, r, "ler resumo do painel", http.StatusOK, res, err)
	}
}

// gerarResumoPainelHTTP: 1 tentativa a cada 5 min por painel (x-limites), contada depois de conferir que quem pede vê
// o painel (quem não vê leva 404 sem gastar a tentativa do dono) e antes do resto do banco e da IA, inclusive a que
// deu 503, para a falha da IA não virar rajada; a GravarResumoPainel garante o limite entre instâncias. O painel privado
// aberto para a equipe conta à parte: ela não vê o resumo que o criador gerou antes.
func gerarResumoPainelHTTP(b Transacional, d Donos, ria ResumoIA) http.HandlerFunc {
	porPainel := limite.Novo(1, limiteResumo)
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		v, err := painelVisivel(r.Context(), db.New(b), quem, id)
		if err != nil {
			responderOuFalhar(w, r, "gerar resumo do painel", http.StatusOK, nil, err)
			return
		}
		if esgotado, espera := porPainel.Tentar(fmt.Sprintf("%s:%s:%t", quem.TenantID, id, lidoPorQuemNaoVe(v))); esgotado {
			sessao.Recusar(w, espera)
			return
		}
		res, err := GerarResumoPainel(r.Context(), b, d, ria, quem, id)
		if cedo, ok := errors.AsType[*ErrResumoCedo](err); ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(cedo.Espera.Seconds())+1))
			sessao.Problema(w, http.StatusTooManyRequests, tituloResumoCedo)
			return
		}
		if errors.Is(err, ErrResumoIndisponivel) {
			sessao.Problema(w, http.StatusServiceUnavailable, tituloResumoIndisponivel)
			return
		}
		responderOuFalhar(w, r, "gerar resumo do painel", http.StatusOK, res, err)
	}
}
