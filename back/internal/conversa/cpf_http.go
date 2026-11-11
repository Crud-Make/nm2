package conversa

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxCPF é o x-limites corpo-max do POST /v1/conversas/{id}/cpf.
const corpoMaxCPF = 256

// RotasCPF entrega o POST /v1/conversas/{id}/cpf: confere o CPF que o cliente informou (spec 026, cenários 12-14).
func RotasCPF(v sessao.Validador, pool *pgxpool.Pool, k contato.ChaveCPF) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), func(w http.ResponseWriter, r *http.Request) {
		confirmarCPFHTTP(w, r, pool, k)
	})
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/cpf", Handler: limitarCorpo(corpoMaxCPF, h)}}
}

// confirmarCPFHTTP: conversa de outro escritório dá 404 antes de ler o corpo; o CPF não vai ao log.
func confirmarCPFHTTP(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, k contato.ChaveCPF) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	if err := conferirConversa(r.Context(), db.New(pool), tenant, id); err != nil {
		responderCPF(w, r, "", err)
		return
	}
	var corpo struct {
		CPF string `json:"cpf"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxCPF))
	dec.DisallowUnknownFields() // additionalProperties: false
	err := dec.Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil || corpo.CPF == "" {
		sessao.Problema(w, http.StatusBadRequest, "cpf obrigatorio")
		return
	}
	resultado, err := ConfirmarCPF(r.Context(), pool, k, tenant, id, corpo.CPF)
	responderCPF(w, r, resultado, err)
}

func responderCPF(w http.ResponseWriter, r *http.Request, resultado string, err error) {
	switch {
	case err == nil:
		responder(w, http.StatusOK, map[string]string{"resultado": resultado})
	case errors.Is(err, ErrNaoEncontrada), errors.Is(err, contato.ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
	case errors.Is(err, contato.ErrSemChaveCPF):
		slog.ErrorContext(r.Context(), "caixa: CPF_CHAVE ausente")
		sessao.Problema(w, http.StatusServiceUnavailable, "conferencia de cpf desligada")
	default:
		falhar(w, r, "confirmar cpf", err)
	}
}
