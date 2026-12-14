package processo

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const corpoMaxCaixa = 1024

// RotasCaixas entrega as rotas das caixas de movimentação, para qualquer pessoa da equipe (spec 069, cenário 3).
func RotasCaixas(v sessao.Validador, pool *pgxpool.Pool) []rota.Rota {
	equipe := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	const base = "/v1/conexoes/outlook/caixas"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: base, Handler: equipe(60, listarCaixasHTTP(pool))},
		{Metodo: http.MethodPost, Caminho: base, Handler: limitarCorpo(corpoMaxCaixa, equipe(30, criarCaixaHTTP(pool)))},
		{Metodo: http.MethodPatch, Caminho: base + "/{id}", Handler: limitarCorpo(corpoMaxCaixa, equipe(30, atualizarCaixaHTTP(pool)))},
		{Metodo: http.MethodDelete, Caminho: base + "/{id}", Handler: equipe(30, removerCaixaHTTP(pool))},
	}
}

func listarCaixasHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		out, err := ListarCaixas(r.Context(), pool, tenant)
		if err != nil {
			falhar(w, r, "listar caixas", err)
			return
		}
		responder(w, out)
	}
}

func criarCaixaHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Nome          string      `json:"nome"`
			EmailOrigem   string      `json:"emailOrigem"`
			ResponsavelID pgtype.UUID `json:"responsavelId"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err, tituloCaixaInvalida)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		out, err := CriarCaixa(r.Context(), pool, tenant, NovaCaixa(c))
		if err != nil {
			erroCaixa(w, r, err)
			return
		}
		responderCom(w, http.StatusCreated, out)
	}
}

func atualizarCaixaHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDaRota(w, r)
		if !ok {
			return
		}
		m, err := lerMudancaCaixa(r)
		if err != nil {
			recusarCorpo(w, err, tituloCaixaInvalida)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		out, err := AtualizarCaixa(r.Context(), pool, tenant, id, m)
		if err != nil {
			erroCaixa(w, r, err)
			return
		}
		responder(w, out)
	}
}

// lerMudancaCaixa separa responsavelId ausente (não mexe) de null (tira o responsável).
func lerMudancaCaixa(r *http.Request) (MudancaCaixa, error) {
	var c struct {
		Nome          *string         `json:"nome"`
		ResponsavelID json.RawMessage `json:"responsavelId"`
		Ativa         *bool           `json:"ativa"`
	}
	if err := lerCorpo(r, &c); err != nil {
		return MudancaCaixa{}, err
	}
	m := MudancaCaixa{Nome: c.Nome, Ativa: c.Ativa, MudarResponsavel: c.ResponsavelID != nil}
	if m.MudarResponsavel {
		if err := json.Unmarshal(c.ResponsavelID, &m.ResponsavelID); err != nil {
			return MudancaCaixa{}, err
		}
	}
	return m, nil
}

func removerCaixaHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDaRota(w, r)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if err := RemoverCaixa(r.Context(), pool, tenant, id); err != nil {
			erroCaixa(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

const tituloCaixaInvalida = "Dados da caixa inválidos: confira o nome, o e-mail e o responsável"

func erroCaixa(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrCaixaInvalida):
		sessao.Problema(w, http.StatusBadRequest, tituloCaixaInvalida)
	case errors.Is(err, ErrCaixaRepetida):
		sessao.Problema(w, http.StatusConflict, "Esse e-mail já está cadastrado")
	case errors.Is(err, ErrCaixaNaoAchada):
		sessao.Problema(w, http.StatusNotFound, "Caixa não encontrada")
	default:
		falhar(w, r, "caixa de movimentação", err)
	}
}
