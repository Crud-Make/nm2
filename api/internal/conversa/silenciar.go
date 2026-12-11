package conversa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxSilenciar é o x-limites corpo-max do PUT /v1/conversas/{id}/silenciada.
const corpoMaxSilenciar = 256

// duracoesSilencio são as opções do NM ONE (ItemConversa.tsx:234-240); "sempre" (ou corpo vazio) não vence.
var duracoesSilencio = map[string]time.Duration{"8h": 8 * time.Hour, "1semana": 7 * 24 * time.Hour, "sempre": 0}

// Silenciar liga o silêncio até ate (nil = sempre); vencido, a leitura já devolve não silenciada.
// Conversa de outro tenant dá ErrNaoEncontrada.
func Silenciar(ctx context.Context, b Banco, tenantID, conversaID pgtype.UUID, ate *time.Time) error {
	p := db.MarcarConversaParams{TenantID: tenantID, ID: conversaID, Silenciada: pgtype.Bool{Bool: true, Valid: true}}
	if ate != nil {
		p.SilenciadaAte = pgtype.Timestamptz{Time: *ate, Valid: true}
	}
	n, err := db.New(b).MarcarConversa(ctx, p)
	if err != nil {
		return fmt.Errorf("silenciar conversa: %w", err)
	}
	if n == 0 {
		return ErrNaoEncontrada
	}
	return nil
}

// silenciar é o PUT /v1/conversas/{id}/silenciada: corpo opcional {"duracao": "8h"|"1semana"|"sempre"}.
func (m *Modulo) silenciar(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	var corpo struct {
		Duracao string `json:"duracao"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxSilenciar))
	dec.DisallowUnknownFields()
	err := dec.Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if errors.Is(err, io.EOF) {
		err = nil // sem corpo: sempre, como antes
	}
	if corpo.Duracao == "" {
		corpo.Duracao = "sempre"
	}
	d, valida := duracoesSilencio[corpo.Duracao]
	if err != nil || !valida {
		sessao.Problema(w, http.StatusBadRequest, "duracao invalida")
		return
	}
	var ate *time.Time
	if d > 0 {
		t := time.Now().Add(d)
		ate = &t
	}
	tenant, _ := sessao.TenantID(r.Context())
	err = Silenciar(r.Context(), m.pool, tenant, id, ate)
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		return
	}
	if err != nil {
		falhar(w, r, "silenciar conversa", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// horaOuNil devolve nil para o timestamp nulo.
func horaOuNil(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}
