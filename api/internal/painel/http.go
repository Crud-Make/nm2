package painel

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/financeiro"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMax é o corpo-max do POST do clique no contrato (x-limites: 256 bytes).
const corpoMax = 256

// Rotas entrega o Meu Painel Empresarial (049-A), o Jurídico (049-B), a semana (088) e o registro do clique em cartão, com sessão e limite do contrato.
func Rotas(v sessao.Validador, b Banco, nomes Nomes) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/painel/empresarial",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), empresarialHTTP(b, nomes))},
		{Metodo: http.MethodGet, Caminho: "/v1/painel/juridico",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), juridicoHTTP(b, nomes))},
		{Metodo: http.MethodGet, Caminho: "/v1/painel/semana",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), semanaHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/painel/cartao-clicado",
			Handler: limitarCorpo(sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), cliqueHTTP(b)))},
	}
}

func empresarialHTTP(b Banco, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		periodo := r.URL.Query().Get("periodo")
		if periodo == "" {
			periodo = financeiro.Mensal
		}
		if periodo != financeiro.Mensal && periodo != financeiro.Semanal {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Período inválido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		p, err := VerEmpresarial(r.Context(), b, nomes, quem, periodo, time.Now())
		if err != nil {
			slog.ErrorContext(r.Context(), "painel: ver empresarial", "erro", err)
			sessao.Problema(w, http.StatusServiceUnavailable, "Não foi possível carregar o painel agora")
			return
		}
		// a medição não derruba a leitura: falhou, só registra no log
		if err := registrar(r.Context(), b, quem, EventoAberto, eventos.Dados{"area": "empresarial", "periodo": periodo}); err != nil {
			slog.WarnContext(r.Context(), "painel: evento aberto", "erro", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(p); err != nil {
			slog.WarnContext(r.Context(), "painel: escrever resposta", "erro", err)
		}
	}
}

func juridicoHTTP(b Banco, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		p, err := VerJuridico(r.Context(), b, nomes, quem, time.Now())
		if err != nil {
			slog.ErrorContext(r.Context(), "painel: ver jurídico", "erro", err)
			sessao.Problema(w, http.StatusServiceUnavailable, "Não foi possível carregar o painel agora")
			return
		}
		if err := registrar(r.Context(), b, quem, EventoAberto, eventos.Dados{"area": "juridico"}); err != nil {
			slog.WarnContext(r.Context(), "painel: evento aberto", "erro", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(p); err != nil {
			slog.WarnContext(r.Context(), "painel: escrever resposta", "erro", err)
		}
	}
}

func cliqueHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var corpo struct {
			Cartao string `json:"cartao"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&corpo); err != nil {
			if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
				sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
				return
			}
			sessao.Problema(w, http.StatusBadRequest, "Corpo inválido")
			return
		}
		if !Cartoes[corpo.Cartao] {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Cartão inválido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := registrar(r.Context(), b, quem, EventoCartaoClicado, eventos.Dados{"cartao": corpo.Cartao}); err != nil {
			slog.ErrorContext(r.Context(), "painel: evento clique", "erro", err)
			sessao.Problema(w, http.StatusServiceUnavailable, "Não foi possível registrar agora")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// limitarCorpo recusa com 413 o corpo grande antes da sessão; o sem Content-Length para na leitura.
func limitarCorpo(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMax {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, corpoMax)
		h(w, r)
	}
}
