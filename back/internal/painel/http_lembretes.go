package painel

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpo-max do contrato (x-limites) do POST e do PATCH dos lembretes.
const (
	corpoMaxCriar  = 4096
	corpoMaxStatus = 256
)

// RotasLembretes entrega os lembretes do admin para o colaborador (spec 049-C), com sessão, papel e limite do contrato.
func RotasLembretes(v sessao.Validador, b Banco) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/lembretes",
			Handler: sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), listarLembretesHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/lembretes",
			Handler: corpoAte(corpoMaxCriar, sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), criarLembreteHTTP(b)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/lembretes/{id}/status",
			Handler: corpoAte(corpoMaxStatus, sessao.Proteger(v, sessao.Atendente, limite.Novo(60, time.Minute), mudarStatusHTTP(b)))},
	}
}

func listarLembretesHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := r.URL.Query().Get("status")
		if status != "" && status != Pendente && status != Concluido {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Status inválido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		ls, err := ListarLembretes(r.Context(), b, quem, status)
		if err != nil {
			falharLembrete(w, r, err)
			return
		}
		responderJSON(w, r, http.StatusOK, ls)
	}
}

func criarLembreteHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var n NovoLembrete
		if chave := r.Header.Get("Idempotency-Key"); chave != "" {
			var u pgtype.UUID
			if u.Scan(chave) != nil {
				sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key inválida")
				return
			}
			n.Chave = pgtype.Text{String: u.String(), Valid: true}
		}
		var corpo struct {
			ParaUsuarioID string `json:"paraUsuarioId"`
			Mensagem      string `json:"mensagem"`
		}
		if !lerJSON(w, r, &corpo) {
			return
		}
		if n.ParaUsuarioID.Scan(corpo.ParaUsuarioID) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
			return
		}
		n.Mensagem = corpo.Mensagem
		quem, _ := sessao.Ler(r.Context())
		l, err := CriarLembrete(r.Context(), b, quem, n)
		switch {
		case errors.Is(err, ErrMensagemInvalida):
			sessao.Problema(w, http.StatusUnprocessableEntity, "A mensagem precisa ter de 1 a 500 caracteres")
		case errors.Is(err, ErrDestinatarioInvalido):
			sessao.Problema(w, http.StatusUnprocessableEntity, "Destinatário não é um colaborador ativo do escritório")
		case err != nil:
			falharLembrete(w, r, err)
		default:
			responderJSON(w, r, http.StatusCreated, l)
		}
	}
}

func mudarStatusHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, "Lembrete não encontrado")
			return
		}
		var corpo struct {
			Status string `json:"status"`
		}
		if !lerJSON(w, r, &corpo) {
			return
		}
		if corpo.Status != Pendente && corpo.Status != Concluido {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Status inválido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		l, err := MudarStatusLembrete(r.Context(), b, quem, id, corpo.Status)
		switch {
		case errors.Is(err, ErrLembreteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Lembrete não encontrado")
		case err != nil:
			falharLembrete(w, r, err)
		default:
			responderJSON(w, r, http.StatusOK, l)
		}
	}
}

// lerJSON decodifica o corpo estrito; false = já respondeu 413 ou 400.
func lerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return false
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "Corpo inválido")
		return false
	}
	return true
}

func falharLembrete(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "painel: lembretes", "erro", err)
	sessao.Problema(w, http.StatusServiceUnavailable, "Não foi possível agora")
}

func responderJSON(w http.ResponseWriter, r *http.Request, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.WarnContext(r.Context(), "painel: escrever resposta", "erro", err)
	}
}

// corpoAte recusa com 413 o corpo acima do limite antes da sessão; o sem Content-Length para na leitura.
func corpoAte(limiteBytes int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > limiteBytes {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, limiteBytes)
		h(w, r)
	}
}
