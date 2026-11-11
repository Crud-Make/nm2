package whatsapp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
	"github.com/Crud-Make/nm2/back/internal/whatsapp/internal/db"
)

// verificar é o GET com que a Meta confirma a URL; hub.mode e challenge são conferidos antes do banco.
func (m *Modulo) verificar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	// Devolver o número convertido, e não o texto recebido, impede XSS.
	challenge, err := strconv.ParseUint(q.Get("hub.challenge"), 10, 64)
	if q.Get("hub.mode") != "subscribe" || err != nil {
		http.Error(w, "verificação inválida", http.StatusForbidden)
		return
	}
	canal, err := db.New(m.pool).CanalPorToken(r.Context(), meta.HashToken(r.PathValue("token")))
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "verificação inválida", http.StatusForbidden)
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "webhook whatsapp: buscar canal", "erro", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	if !meta.MesmoToken(canal.VerifyTokenHash, q.Get("hub.verify_token")) {
		http.Error(w, "verificação inválida", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.WriteString(w, strconv.FormatUint(challenge, 10)) // falha aqui só significa que a Meta já desligou
}

// receber não interpreta o corpo: grava e enfileira, para nada se perder se o processamento falhar.
func (m *Modulo) receber(w http.ResponseWriter, r *http.Request) {
	corpo, ok := meta.LerCorpo(w, r)
	if !ok {
		return
	}
	if !meta.AssinaturaValida(m.segredo, corpo, r.Header.Get("X-Hub-Signature-256")) {
		http.Error(w, "assinatura inválida", http.StatusUnauthorized)
		return
	}

	err := m.gravar(r.Context(), r.PathValue("token"), corpo)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		http.Error(w, "canal não encontrado", http.StatusNotFound)
	case err != nil:
		// 5xx: a Meta reenvia e nada se perde.
		slog.ErrorContext(r.Context(), "webhook whatsapp: gravar", "erro", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
	default:
		w.WriteHeader(http.StatusOK)
	}
}

func (m *Modulo) gravar(ctx context.Context, token string, corpo []byte) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		canal, err := q.CanalPorToken(ctx, meta.HashToken(token))
		if err != nil {
			return fmt.Errorf("buscar canal: %w", err)
		}
		id, err := q.GravarWebhook(ctx, db.GravarWebhookParams{TenantID: canal.TenantID, CanalID: canal.ID, Corpo: corpo})
		if err != nil {
			return fmt.Errorf("gravar corpo: %w", err)
		}
		if _, err := m.fila.InsertTx(ctx, tx, ProcessarArgs{WebhookID: id.String()}, nil); err != nil {
			return fmt.Errorf("enfileirar processamento: %w", err)
		}
		return nil
	})
}
