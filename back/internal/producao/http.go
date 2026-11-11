package producao

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// errCorpoGrande vira 413: corpo sem Content-Length que passou do limite na leitura.
var errCorpoGrande = errors.New("corpo grande demais")

// limitarCorpo recusa com 413 o corpo grande antes da sessão; o sem Content-Length para na leitura (lerCorpo).
func limitarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maximo)
		h(w, r)
	}
}

// lerCorpo decodifica o JSON recusando campo fora do contrato (additionalProperties: false).
func lerCorpo(r *http.Request, destino any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		return errCorpoGrande
	}
	return err
}

// recusarCorpo responde 413 ao corpo que passou do limite e 400 ao resto.
func recusarCorpo(w http.ResponseWriter, err error) {
	if errors.Is(err, errCorpoGrande) {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
}

// idDoCaminho lê o {id}; inválido responde 404, como recurso que não existe.
func idDoCaminho(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, "Não encontrado")
		return id, false
	}
	return id, true
}

// uuidOpcional aceita vazio (nulo) ou um uuid válido.
func uuidOpcional(s string, destino *pgtype.UUID) bool {
	return s == "" || destino.Scan(s) == nil
}

func identidade(r *http.Request) sessao.Identidade {
	id, _ := sessao.Ler(r.Context())
	return id
}

func responder(w http.ResponseWriter, status int, corpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(corpo); err != nil {
		slog.Warn("producao: escrever resposta", "erro", err) // cliente que já foi embora
	}
}

// falhar loga o erro interno e responde 500 sem detalhe.
func falhar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	slog.ErrorContext(r.Context(), "producao: "+onde, "erro", err)
	sessao.Problema(w, http.StatusInternalServerError, "erro interno")
}
