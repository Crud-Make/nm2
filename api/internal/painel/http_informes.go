package painel

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxInforme é o corpo-max do contrato (x-limites) do POST /v1/informes.
const corpoMaxInforme = 4096

// Textos de erro das rotas de informe (o front mostra o title).
const (
	msgInformeInvalido      = "O informe precisa ter de 1 a 500 caracteres"
	msgPrioridadeInvalida   = "Prioridade inválida"
	msgAlteracaoVazia       = "Mande o texto ou a prioridade"
	msgInformeNaoEncontrado = "Informe não encontrado"
)

// RotasInformes entrega o quadro de informes (spec 088 e 095), o ranking da semana ou do mês (095 e 097) e as
// pendências da pessoa logada (096 e 097), com sessão, papel e limite do contrato.
func RotasInformes(v sessao.Validador, b Banco) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/informes",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), listarInformesHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/informes",
			Handler: corpoAte(corpoMaxInforme, sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), criarInformeHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/informes/{id}",
			Handler: corpoAte(corpoMaxInforme, sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), alterarInformeHTTP(b)))},
		{Metodo: http.MethodPost, Caminho: "/v1/informes/{id}/encerrar",
			Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), encerrarInformeHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/painel/ranking-semana",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), rankingHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/painel/pendencias-equipe",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), pendenciasEquipeHTTP(b))},
	}
}

func listarInformesHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		is, err := ListarInformes(r.Context(), b, quem)
		if err != nil {
			falharInforme(w, r, err)
			return
		}
		responderJSON(w, r, http.StatusOK, is)
	}
}

func criarInformeHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var chave pgtype.UUID
		if c := r.Header.Get("Idempotency-Key"); c != "" && chave.Scan(c) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key inválida")
			return
		}
		var corpo struct {
			Texto      string `json:"texto"`
			Prioridade string `json:"prioridade"`
		}
		if !lerJSON(w, r, &corpo) {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		i, err := CriarInforme(r.Context(), b, quem, corpo.Texto, corpo.Prioridade, chave)
		responderInforme(w, r, http.StatusCreated, i, err)
	}
}

func alterarInformeHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, msgInformeNaoEncontrado)
			return
		}
		var corpo AlteracaoDoInforme
		if !lerJSON(w, r, &corpo) {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		i, err := AlterarInforme(r.Context(), b, quem, id, corpo)
		responderInforme(w, r, http.StatusOK, i, err)
	}
}

// responderInforme traduz os erros de criar e alterar para o código do contrato.
func responderInforme(w http.ResponseWriter, r *http.Request, codigo int, i Informe, err error) {
	switch {
	case errors.Is(err, ErrInformeInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, msgInformeInvalido)
	case errors.Is(err, ErrPrioridadeInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, msgPrioridadeInvalida)
	case errors.Is(err, ErrAlteracaoVazia):
		sessao.Problema(w, http.StatusUnprocessableEntity, msgAlteracaoVazia)
	case errors.Is(err, ErrInformeNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, msgInformeNaoEncontrado)
	case err != nil:
		falharInforme(w, r, err)
	default:
		responderJSON(w, r, codigo, i)
	}
}

func encerrarInformeHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, msgInformeNaoEncontrado)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		err := EncerrarInforme(r.Context(), b, quem, id)
		switch {
		case errors.Is(err, ErrInformeNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, msgInformeNaoEncontrado)
		case err != nil:
			falharInforme(w, r, err)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}

// rankingHTTP é o GET /v1/painel/ranking-semana?periodo=semana|mes (spec 095 e 097).
func rankingHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		rk, err := VerRanking(r.Context(), b, quem, time.Now(), r.URL.Query().Get("periodo"))
		if errors.Is(err, ErrPeriodoInvalido) {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Período deve ser semana ou mes")
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "painel: ranking da semana", "erro", err)
			sessao.Problema(w, http.StatusServiceUnavailable, "Não foi possível carregar o ranking agora")
			return
		}
		responderJSON(w, r, http.StatusOK, rk)
	}
}

// pendenciasEquipeHTTP é o GET /v1/painel/pendencias-equipe (spec 096 e 097: só a pessoa logada).
func pendenciasEquipeHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		p, err := VerPendenciasDaEquipe(r.Context(), b, quem, time.Now())
		if err != nil {
			slog.ErrorContext(r.Context(), "painel: pendências da equipe", "erro", err)
			sessao.Problema(w, http.StatusServiceUnavailable, "Não foi possível carregar as pendências agora")
			return
		}
		responderJSON(w, r, http.StatusOK, p)
	}
}

func falharInforme(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "painel: informes", "erro", err)
	sessao.Problema(w, http.StatusServiceUnavailable, "Não foi possível agora")
}
