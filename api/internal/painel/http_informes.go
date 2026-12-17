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
	msgInformeNaoEncontrado = "Informe não encontrado"
)

// RotasInformes entrega o informe da equipe (spec 088), com sessão, papel e limite do contrato.
func RotasInformes(v sessao.Validador, b Banco) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/informes",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), listarInformesHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/informes",
			Handler: corpoAte(corpoMaxInforme, sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), criarInformeHTTP(b)))},
		{Metodo: http.MethodPost, Caminho: "/v1/informes/{id}/encerrar",
			Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), encerrarInformeHTTP(b))},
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
			Texto string `json:"texto"`
		}
		if !lerJSON(w, r, &corpo) {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		i, err := CriarInforme(r.Context(), b, quem, corpo.Texto, chave)
		switch {
		case errors.Is(err, ErrInformeInvalido):
			sessao.Problema(w, http.StatusUnprocessableEntity, msgInformeInvalido)
		case err != nil:
			falharInforme(w, r, err)
		default:
			responderJSON(w, r, http.StatusCreated, i)
		}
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

func falharInforme(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "painel: informes", "erro", err)
	sessao.Problema(w, http.StatusServiceUnavailable, "Não foi possível agora")
}
