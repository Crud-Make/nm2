package ligacao

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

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
	case errors.Is(err, ErrProibido):
		sessao.Problema(w, http.StatusForbidden, "so o admin ou quem enviou apaga")
	case errors.Is(err, ErrConflito):
		sessao.Problema(w, http.StatusConflict, "ja esta ouvindo")
	case errors.Is(err, ErrGrande):
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "O áudio é grande demais (limite de 25 MB).")
	case errors.Is(err, ErrInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "audio em formato nao aceito (mp3, m4a, ogg, opus, wav ou webm)")
	default:
		slog.ErrorContext(r.Context(), "ligacao", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

func idDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
		return id, false
	}
	return id, true
}

func (s *Servico) enviarHTTP(w http.ResponseWriter, r *http.Request) {
	contato, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	if err := s.conferirContato(r.Context(), quem.TenantID, contato); err != nil {
		falhar(w, r, err) // outro tenant: 404 antes de olhar chave e corpo (item 11)
		return
	}
	var k pgtype.UUID
	chave := r.Header.Get("Idempotency-Key")
	if chave != "" && k.Scan(chave) != nil {
		sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key invalida")
		return
	}
	audio, err := lerAudioDoForm(r)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande || errors.Is(err, ErrGrande) {
		falhar(w, r, ErrGrande)
		return
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "envie o campo audio")
		return
	}
	d, err := s.Enviar(r.Context(), quem, contato, chave, audio)
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusAccepted, d.Ligacao)
}

// lerAudioDoForm lê só o campo audio do multipart, sem gravar temporário em disco.
func lerAudioDoForm(r *http.Request) ([]byte, error) {
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, err
	}
	for {
		p, err := mr.NextPart()
		if err != nil {
			return nil, err
		}
		if p.FormName() != "audio" {
			continue
		}
		dados, err := io.ReadAll(io.LimitReader(p, AudioMaximo+1))
		if err != nil {
			return nil, err
		}
		if len(dados) > AudioMaximo {
			return nil, ErrGrande
		}
		return dados, nil
	}
}

func (s *Servico) listarHTTP(w http.ResponseWriter, r *http.Request) {
	contato, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	itens, err := s.Listar(r.Context(), tenant, contato)
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusOK, itens)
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

func (s *Servico) apagarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	if err := s.Apagar(r.Context(), quem, id); err != nil {
		falhar(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Servico) reprocessarHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	d, err := s.Reprocessar(r.Context(), tenant, id)
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusAccepted, d.Ligacao)
}

// audioHTTP serve o áudio pela sessão (item 13); Range fica com o http.ServeContent (player de áudio).
func (s *Servico) audioHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	audio, mime, err := s.Audio(r.Context(), tenant, id)
	if err != nil {
		falhar(w, r, err)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Cache-Control", "private, no-store")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(audio))
}
