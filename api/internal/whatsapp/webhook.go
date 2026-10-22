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

	"github.com/Crud-Make/nm2/api/internal/whatsapp/internal/db"
)

// verificar responde ao GET com que a Meta confirma a URL de callback.
// O hub.mode é conferido antes de tocar no banco.
func (m *Modulo) verificar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("hub.mode") != "subscribe" {
		http.Error(w, "verificação inválida", http.StatusForbidden)
		return
	}
	canal, err := db.New(m.pool).CanalPorToken(r.Context(), hashToken(r.PathValue("token")))
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		slog.ErrorContext(r.Context(), "webhook whatsapp: buscar canal", "erro", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	// O challenge da Meta é um inteiro: devolver o número convertido, e não o texto recebido, impede refletir
	// conteúdo arbitrário de volta (XSS).
	challenge, errChallenge := strconv.ParseUint(q.Get("hub.challenge"), 10, 64)
	if err != nil || errChallenge != nil || !mesmoToken(canal.VerifyTokenHash, q.Get("hub.verify_token")) {
		http.Error(w, "verificação inválida", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.WriteString(w, strconv.FormatUint(challenge, 10)) // falha aqui só significa que a Meta já desligou
}

// receber confere a assinatura, grava o corpo cru e enfileira o processamento na mesma transação.
// Nada do corpo é interpretado aqui: se o processamento falhar depois, o corpo já está salvo.
func (m *Modulo) receber(w http.ResponseWriter, r *http.Request) {
	corpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, corpoMax))
	if err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			http.Error(w, "corpo grande demais", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "corpo ilegível", http.StatusBadRequest)
		return
	}
	if !assinaturaValida(m.segredo, corpo, r.Header.Get("X-Hub-Signature-256")) {
		http.Error(w, "assinatura inválida", http.StatusUnauthorized)
		return
	}

	err = m.gravar(r.Context(), r.PathValue("token"), corpo)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		http.Error(w, "canal não encontrado", http.StatusNotFound)
	case err != nil:
		// 5xx faz a Meta reenviar; o corpo não foi gravado, então nada se perde.
		slog.ErrorContext(r.Context(), "webhook whatsapp: gravar", "erro", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
	default:
		w.WriteHeader(http.StatusOK)
	}
}

func (m *Modulo) gravar(ctx context.Context, token string, corpo []byte) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		canal, err := q.CanalPorToken(ctx, hashToken(token))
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
