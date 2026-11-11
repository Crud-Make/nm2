package recrutamento

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

func escrever(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // cliente pode ter ido embora
}

// falhar traduz o erro do caso de uso; o interno vira 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
	case errors.Is(err, ErrConflito):
		sessao.Problema(w, http.StatusConflict, "ja decidido ou mudou enquanto isso")
	case errors.Is(err, ErrInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "dados invalidos")
	default:
		slog.ErrorContext(r.Context(), "recrutamento", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

func lerJSON(w http.ResponseWriter, r *http.Request, destino any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return false
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
		return false
	}
	return true
}

func idDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return id, false
	}
	return id, true
}

func (s *Servico) listarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	q := r.URL.Query()
	pagina := 1
	if v := q.Get("pagina"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 10000 {
			sessao.Problema(w, http.StatusBadRequest, "pagina invalida")
			return
		}
		pagina = n
	}
	if len(q.Get("busca")) > 100 {
		sessao.Problema(w, http.StatusBadRequest, "busca longa demais")
		return
	}
	itens, err := s.Listar(r.Context(), tenant, q.Get("status"), q.Get("busca"), pagina)
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusOK, map[string]any{"itens": itens})
}

func (s *Servico) cadastrarHTTP(w http.ResponseWriter, r *http.Request) {
	var n Novo
	if !lerJSON(w, r, &n) {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	c, err := s.Cadastrar(r.Context(), quem, n)
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusCreated, c)
}

func (s *Servico) verHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	d, err := s.Ver(r.Context(), tenant, id)
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusOK, d)
}

func (s *Servico) fotoHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	dados, mime, err := s.Foto(r.Context(), tenant, id)
	if err != nil {
		falhar(w, r, err)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(dados) // cliente pode ter ido embora
}

// decidirHTTP serve as duas decisões de pessoa (assinatura e candidato).
func (s *Servico) decidirHTTP(f func(*Servico, *http.Request, sessao.Identidade, pgtype.UUID, string) (Detalhe, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r)
		if !ok {
			return
		}
		var c struct {
			Decisao string `json:"decisao"`
		}
		if !lerJSON(w, r, &c) {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		d, err := f(s, r, quem, id, c.Decisao)
		if err != nil {
			falhar(w, r, err)
			return
		}
		escrever(w, http.StatusOK, d)
	}
}

func (s *Servico) verPublicoHTTP(w http.ResponseWriter, r *http.Request) {
	p, err := s.VerPublico(r.Context(), r.PathValue("token"))
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusOK, p)
}

func (s *Servico) enviarFotoHTTP(w http.ResponseWriter, r *http.Request) {
	f, _, err := r.FormFile("foto")
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "A foto passa de 8 MB")
		return
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "envie a foto no campo foto")
		return
	}
	defer f.Close() //nolint:errcheck // só leitura
	dados, err := io.ReadAll(io.LimitReader(f, fotoMaxima+1))
	if err != nil || len(dados) > fotoMaxima {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "A foto passa de 8 MB")
		return
	}
	p, err := s.EnviarFoto(r.Context(), r.PathValue("token"), dados)
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusAccepted, p)
}
