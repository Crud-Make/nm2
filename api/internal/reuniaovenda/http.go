package reuniaovenda

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Rotas entrega as rotas da reunião de venda, com sessão e limites do contrato.
func Rotas(v sessao.Validador, b Banco, a *Analisador, soniox string) []rota.Rota {
	p := func(n int, d time.Duration, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(n, d), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/contatos/{id}/reunioes-venda", Handler: p(60, time.Minute, func(w http.ResponseWriter, r *http.Request) {
			quem, id := ident(r)
			l, err := Listar(r.Context(), b, quem.TenantID, id)
			responder(w, r, http.StatusOK, l, err)
		})},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/reunioes-venda", Handler: corpoAntes(2048, p(30, time.Minute, func(w http.ResponseWriter, r *http.Request) {
			var n Nova
			if !lerCorpo(w, r, 2048, &n) {
				return
			}
			quem, id := ident(r)
			out, err := Criar(r.Context(), b, quem, id, n)
			responder(w, r, http.StatusCreated, out, err)
		}))},
		{Metodo: http.MethodGet, Caminho: "/v1/reunioes-venda/{id}", Handler: p(60, time.Minute, func(w http.ResponseWriter, r *http.Request) {
			quem, id := ident(r)
			out, err := Ver(r.Context(), b, quem.TenantID, id)
			responder(w, r, http.StatusOK, out, err)
		})},
		{Metodo: http.MethodPost, Caminho: "/v1/reunioes-venda/{id}/transcricao", Handler: corpoAntes(212992, p(30, time.Minute, func(w http.ResponseWriter, r *http.Request) {
			var c struct {
				Transcricao string `json:"transcricao"`
			}
			if !lerCorpo(w, r, 212992, &c) {
				return
			}
			quem, id := ident(r)
			out, err := GravarTranscricao(r.Context(), b, quem.TenantID, id, c.Transcricao)
			responder(w, r, http.StatusOK, out, err)
		}))},
		{Metodo: http.MethodPost, Caminho: "/v1/reunioes-venda/{id}/chave-transcricao", Handler: p(10, time.Minute, chaveTranscricao(b, soniox))},
		{Metodo: http.MethodPost, Caminho: "/v1/reunioes-venda/{id}/analise", Handler: p(20, time.Hour, func(w http.ResponseWriter, r *http.Request) {
			quem, id := ident(r)
			out, err := a.Analisar(r.Context(), quem, id)
			responder(w, r, http.StatusOK, out, err)
		})},
		{Metodo: http.MethodPost, Caminho: "/v1/reunioes-venda/{id}/tarefas", Handler: corpoAntes(1024, p(30, time.Minute, func(w http.ResponseWriter, r *http.Request) {
			var c struct {
				Indices []int `json:"indices"`
			}
			if !lerCorpo(w, r, 1024, &c) {
				return
			}
			quem, id := ident(r)
			out, err := AceitarTarefas(r.Context(), b, quem, id, c.Indices)
			responder(w, r, http.StatusOK, out, err)
		}))},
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
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "Não encontrado")
		return
	case errors.Is(err, ErrConflito):
		sessao.Problema(w, http.StatusConflict, "A reunião ainda não tem transcrição ou análise")
		return
	case errors.Is(err, ErrInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Dados inválidos")
		return
	case errors.Is(err, ErrIndisponivel):
		slog.WarnContext(r.Context(), "reuniaovenda: análise indisponível", "erro", err)
		sessao.Problema(w, http.StatusServiceUnavailable, "Análise indisponível agora")
		return
	case err != nil:
		slog.ErrorContext(r.Context(), "reuniaovenda", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "Erro interno")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.WarnContext(r.Context(), "reuniaovenda: escrever resposta", "erro", err)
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

func chaveTranscricao(b Banco, soniox string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, id := ident(r)
		out, err := EmitirChaveTranscricao(r.Context(), b, soniox, quem.TenantID, id)
		switch {
		case errors.Is(err, ErrSemSoniox):
			sessao.Problema(w, http.StatusServiceUnavailable, "Transcrição não configurada")
		case errors.Is(err, ErrIndisponivel):
			slog.WarnContext(r.Context(), "reuniaovenda: chave do soniox", "erro", err)
			sessao.Problema(w, http.StatusBadGateway, "Transcrição indisponível agora")
		default:
			responder(w, r, http.StatusCreated, out, err)
		}
	}
}
