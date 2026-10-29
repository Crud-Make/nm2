package conversa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxLida é o x-limites corpo-max do POST /lida.
const corpoMaxLida = 1024

// limitarCorpo recusa com 413 o corpo grande antes da sessão: ninguém gasta consulta de sessão com corpo que não serve.
func limitarCorpo(maximo int64, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maximo {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}

// lida é o POST /v1/conversas/{id}/lida: zera as não lidas até vistaAte e avisa as outras telas.
func (m *Modulo) lida(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	var corpo struct {
		VistaAte *time.Time `json:"vistaAte"`
	}
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxLida)).Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil || corpo.VistaAte == nil {
		sessao.Problema(w, http.StatusBadRequest, "vistaAte invalido")
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	naoLidas, err := m.marcarLida(r.Context(), tenant, id, *corpo.VistaAte)
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		return
	}
	if err != nil {
		falhar(w, r, "marcar lida", err)
		return
	}
	responder(w, http.StatusOK, map[string]int32{"naoLidas": naoLidas})
}

// assumir é o POST /v1/conversas/{id}/assumir; já assumida por outro dá 409 com o nome dele.
func (m *Modulo) assumir(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	c, err := Assumir(r.Context(), m.pool, quem.TenantID, id, quem.UsuarioID)
	if outro, ja := errors.AsType[*JaAssumidaError](err); ja {
		m.recusarAssumida(w, r, outro)
		return
	}
	if err == nil && m.aoAssumir != nil {
		// A conversa já está com a pessoa: a falha aqui só vai ao log, e o disparo confere o atendimento de novo.
		if errAo := m.aoAssumir(r.Context(), quem.TenantID, id, quem.UsuarioID); errAo != nil {
			slog.ErrorContext(r.Context(), "conversa: depois de assumir", "erro", errAo)
		}
	}
	m.responderConversa(w, r, c, err)
}

// devolver é o POST /v1/conversas/{id}/devolver; só quem assumiu devolve.
func (m *Modulo) devolver(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	c, err := Devolver(r.Context(), m.pool, quem.TenantID, id, quem.UsuarioID)
	if errors.Is(err, ErrNaoAssumiu) {
		sessao.Problema(w, http.StatusConflict, "so quem assumiu pode devolver")
		return
	}
	m.responderConversa(w, r, c, err)
}

// recusarAssumida responde 409 com o nome de quem assumiu no title, que a tela mostra.
func (m *Modulo) recusarAssumida(w http.ResponseWriter, r *http.Request, outro *JaAssumidaError) {
	nomes, err := m.nomesDe(r.Context(), outro.TenantID, outro.Por)
	if err != nil {
		falhar(w, r, "nome de quem assumiu", err)
		return
	}
	titulo := "Conversa já assumida"
	if nome := nomes[outro.Por]; nome != "" {
		titulo = fmt.Sprintf("Conversa já assumida por %s", nome)
	}
	// O nome vem do banco: precisa do encoder, que o sessao.Problema dispensa.
	escrever(w, http.StatusConflict, "application/problem+json", map[string]any{"status": http.StatusConflict, "title": titulo})
}

// marcarLida abre a transação que o aviso conversa.lida.v1 exige junto do update.
func (m *Modulo) marcarLida(ctx context.Context, tenant, id pgtype.UUID, vistaAte time.Time) (int32, error) {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("abrir transação: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // depois do commit não faz nada
	naoLidas, err := MarcarLida(ctx, tx, tenant, id, vistaAte)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit marcar lida: %w", err)
	}
	return naoLidas, nil
}
