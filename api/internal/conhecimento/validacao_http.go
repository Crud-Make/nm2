package conhecimento

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// RaioXDaRota é o corpo de GET /v1/conhecimento/tarefas/{tarefa}: o raio-X e se a tarefa existe no NM.
type RaioXDaRota interface {
	Base() RaioXTarefa
	NoNM() bool
}

// LerRaioX vem de quem cruza o acervo com as tarefas do NM (api/cmd/nm).
type LerRaioX func(ctx context.Context, tenant pgtype.UUID, tarefa string) (RaioXDaRota, error)

// LerValidacao vem de quem cruza o acervo com as tarefas do NM (api/cmd/nm).
type LerValidacao func(ctx context.Context, tenant pgtype.UUID, arquivo string) (Validacao, error)

// idDaTarefaNaRota é o pattern do {tarefa} no contrato.
var idDaTarefaNaRota = regexp.MustCompile(`^[0-9a-z]{7,12}$`)

const (
	prazoDaValidacao    = 60 * time.Second // o contrato: parcial quando o prazo de 60 s estoura
	arquivoMaximoNaRota = 500
	tituloDadoInvalido  = "dados invalidos"
)

// RotasValidacao entrega o raio-X da tarefa e a validação do acervo (spec 091, 2ª rodada), só do admin.
func RotasValidacao(v sessao.Validador, raioX LerRaioX, validar LerValidacao) []rota.Rota {
	admin := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/conhecimento/tarefas/{tarefa}", Handler: admin(60, raioXDaTarefaHTTP(raioX))},
		{Metodo: http.MethodGet, Caminho: "/v1/conhecimento/validacao", Handler: admin(6, validarAcervoHTTP(validar))},
	}
}

func raioXDaTarefaHTTP(raioX LerRaioX) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tarefa := r.PathValue("tarefa")
		if !idDaTarefaNaRota.MatchString(tarefa) {
			sessao.Problema(w, http.StatusBadRequest, tituloDadoInvalido)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		x, err := raioX(r.Context(), tenant, tarefa)
		if err != nil {
			slog.ErrorContext(r.Context(), "conhecimento: raio-x da tarefa", "erro", err)
			sessao.Problema(w, http.StatusInternalServerError, "erro interno")
			return
		}
		b := x.Base()
		slog.InfoContext(r.Context(), "conhecimento: raio-x da tarefa", "trechos", len(b.Trechos), "fontes", b.Fontes,
			"mencoes", len(b.Mencoes), "problemas", len(b.Problemas), "noNM", x.NoNM())
		responderAcervo(w, x)
	}
}

func validarAcervoHTTP(validar LerValidacao) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		arquivo := r.URL.Query().Get("arquivo")
		if utf8.RuneCountInString(arquivo) > arquivoMaximoNaRota {
			sessao.Problema(w, http.StatusBadRequest, tituloDadoInvalido)
			return
		}
		ctx, cancelar := context.WithTimeout(r.Context(), prazoDaValidacao)
		defer cancelar()
		tenant, _ := sessao.TenantID(r.Context())
		v, err := validar(ctx, tenant, arquivo)
		if err != nil {
			slog.ErrorContext(r.Context(), "conhecimento: validar acervo", "erro", err)
			sessao.Problema(w, http.StatusInternalServerError, "erro interno")
			return
		}
		slog.InfoContext(r.Context(), "conhecimento: validar acervo", "fontes", v.FontesConferidas, "trechos", v.Trechos,
			"exemplos", len(v.Exemplos), "repetidos", v.Duplicidades.TrechosRepetidos, "titulosDiferentes", v.Titulos.Diferentes,
			"parcial", v.Parcial)
		responderAcervo(w, v)
	}
}

func responderAcervo(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v) // cliente que caiu não tem a quem avisar
}
