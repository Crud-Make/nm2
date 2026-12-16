package custos

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

var fuso = func() *time.Location {
	if f, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return f
	}
	return time.FixedZone("-03", -3*60*60)
}()

// Rotas entrega as rotas de custos da plataforma, todas de admin, com os limites do contrato.
func Rotas(v sessao.Validador, b Banco, tetoPadraoDolares float64) []rota.Rota {
	p := func(n int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(n, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/custos/consumo-ia", Handler: p(60, consumo(b, tetoPadraoDolares))},
		{Metodo: http.MethodPut, Caminho: "/v1/custos/teto-ia", Handler: corpoAntes(256, p(30, teto(b)))},
		{Metodo: http.MethodGet, Caminho: "/v1/custos/servicos", Handler: p(60, func(w http.ResponseWriter, r *http.Request) {
			quem, _ := ident(r)
			l, err := ListarCustos(r.Context(), b, quem.TenantID)
			responder(w, r, http.StatusOK, l, err)
		})},
		{Metodo: http.MethodPost, Caminho: "/v1/custos/servicos", Handler: corpoAntes(4096, p(30, salvarCusto(b, http.StatusCreated)))},
		{Metodo: http.MethodPut, Caminho: "/v1/custos/servicos/{id}", Handler: corpoAntes(4096, p(30, salvarCusto(b, http.StatusOK)))},
		{Metodo: http.MethodDelete, Caminho: "/v1/custos/servicos/{id}", Handler: p(30, func(w http.ResponseWriter, r *http.Request) {
			quem, id := ident(r)
			responder(w, r, http.StatusNoContent, nil, ApagarCusto(r.Context(), b, quem.TenantID, id))
		})},
		{Metodo: http.MethodGet, Caminho: "/v1/custos/cartoes", Handler: p(60, func(w http.ResponseWriter, r *http.Request) {
			quem, _ := ident(r)
			l, err := ListarCartoes(r.Context(), b, quem.TenantID)
			responder(w, r, http.StatusOK, l, err)
		})},
		{Metodo: http.MethodPost, Caminho: "/v1/custos/cartoes", Handler: corpoAntes(2048, p(30, func(w http.ResponseWriter, r *http.Request) {
			var e CartaoEntrada
			if !lerCorpo(w, r, 2048, &e) {
				return
			}
			quem, _ := ident(r)
			c, err := CriarCartao(r.Context(), b, quem.TenantID, e)
			responder(w, r, http.StatusCreated, c, err)
		}))},
		{Metodo: http.MethodPut, Caminho: "/v1/custos/cartoes/{id}", Handler: corpoAntes(2048, p(30, func(w http.ResponseWriter, r *http.Request) {
			var e CartaoEntrada
			if !lerCorpo(w, r, 2048, &e) {
				return
			}
			quem, id := ident(r)
			c, err := AtualizarCartao(r.Context(), b, quem.TenantID, id, e)
			responder(w, r, http.StatusOK, c, err)
		}))},
		{Metodo: http.MethodDelete, Caminho: "/v1/custos/cartoes/{id}", Handler: p(30, func(w http.ResponseWriter, r *http.Request) {
			quem, id := ident(r)
			responder(w, r, http.StatusNoContent, nil, ApagarCartao(r.Context(), b, quem.TenantID, id))
		})},
	}
}

// consumo lê o gasto da IA do mês pedido (AAAA-MM) ou do mês corrente em São Paulo.
func consumo(b Banco, tetoPadraoDolares float64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := ident(r)
		agora := time.Now().In(fuso)
		mes := time.Date(agora.Year(), agora.Month(), 1, 0, 0, 0, 0, time.UTC)
		if q := r.URL.Query().Get("mes"); q != "" {
			m, err := time.Parse("2006-01", q)
			if err != nil {
				sessao.Problema(w, http.StatusBadRequest, "Mês inválido")
				return
			}
			mes = m
		}
		c, err := agente.LerConsumoDaIA(r.Context(), b, quem.TenantID, mes)
		if err == nil {
			c.TetoCentavos, c.TetoProprio, err = agente.TetoDoMes(r.Context(), b, quem.TenantID, tetoPadraoDolares)
		}
		responder(w, r, http.StatusOK, c, err)
	}
}

// teto grava o teto mensal da IA em dólares (0 = sem limite) ou, com null, volta ao padrão da plataforma (spec 023, cenário 4).
func teto(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var e struct {
			TetoDolares *float64 `json:"tetoDolares"`
		}
		if !lerCorpo(w, r, 256, &e) {
			return
		}
		quem, _ := ident(r)
		var err error
		if e.TetoDolares == nil {
			err = agente.VoltarTetoAoPadrao(r.Context(), b, quem.TenantID)
		} else if err = agente.DefinirTeto(r.Context(), b, quem.TenantID, *e.TetoDolares); errors.Is(err, agente.ErrTetoInvalido) {
			err = ErrInvalido
		}
		responder(w, r, http.StatusNoContent, nil, err)
	}
}

// salvarCusto cria (sem id no caminho) ou atualiza o custo.
func salvarCusto(b Banco, status int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var e CustoEntrada
		if !lerCorpo(w, r, 4096, &e) {
			return
		}
		quem, id := ident(r)
		if r.PathValue("id") != "" && !id.Valid {
			sessao.Problema(w, http.StatusNotFound, "Não encontrado")
			return
		}
		c, err := SalvarCusto(r.Context(), b, quem.TenantID, id, e)
		responder(w, r, status, c, err)
	}
}

// ident lê quem pede e o id do caminho; id inválido fica !Valid e vira 404 na busca.
func ident(r *http.Request) (sessao.Identidade, pgtype.UUID) {
	quem, _ := sessao.Ler(r.Context())
	var id pgtype.UUID
	_ = id.Scan(r.PathValue("id"))
	return quem, id
}

func lerCorpo(w http.ResponseWriter, r *http.Request, maximo int64, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximo))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "Corpo grande demais")
		} else {
			sessao.Problema(w, http.StatusBadRequest, "Corpo inválido")
		}
		return false
	}
	return true
}

func responder(w http.ResponseWriter, r *http.Request, status int, v any, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "Não encontrado")
		return
	case errors.Is(err, ErrInvalido):
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
		return
	case err != nil:
		slog.ErrorContext(r.Context(), "custos", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "Erro interno")
		return
	}
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.WarnContext(r.Context(), "custos: escrever resposta", "erro", err)
	}
}

// corpoAntes dá 413 antes da sessão quando o Content-Length já passa do corpo-max do contrato.
func corpoAntes(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "Corpo grande demais")
			return
		}
		h(w, r)
	}
}
