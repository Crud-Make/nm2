package instagram

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/instagram/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/meta"
)

func (m *Modulo) verificar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	// Devolver o número convertido, e não o texto recebido, impede XSS.
	challenge, err := strconv.ParseUint(q.Get("hub.challenge"), 10, 64)
	if q.Get("hub.mode") != "subscribe" || err != nil || !meta.MesmoToken(m.verifyTokenHash, q.Get("hub.verify_token")) {
		http.Error(w, "verificação inválida", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.WriteString(w, strconv.FormatUint(challenge, 10)) // falha aqui só significa que a Meta já desligou
}

// receber não interpreta o corpo: no Instagram, uma hora de falha desliga a assinatura da conta.
func (m *Modulo) receber(w http.ResponseWriter, r *http.Request) {
	corpo, ok := meta.LerCorpo(w, r)
	if !ok {
		return
	}
	if !meta.AssinaturaValida(m.segredo, corpo, r.Header.Get("X-Hub-Signature-256")) {
		http.Error(w, "assinatura inválida", http.StatusUnauthorized)
		return
	}
	if err := m.gravar(r.Context(), corpo); err != nil {
		slog.ErrorContext(r.Context(), "webhook instagram: gravar", "erro", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (m *Modulo) gravar(ctx context.Context, corpo []byte) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		id, err := db.New(tx).GravarWebhook(ctx, corpo)
		if err != nil {
			return fmt.Errorf("gravar corpo: %w", err)
		}
		if _, err := m.fila.InsertTx(ctx, tx, ProcessarArgs{WebhookID: id.String()}, nil); err != nil {
			return fmt.Errorf("enfileirar processamento: %w", err)
		}
		return nil
	})
}
