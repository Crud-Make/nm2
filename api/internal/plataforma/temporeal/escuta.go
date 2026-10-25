package temporeal

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	esperaMaxima   = 30 * time.Second
	prazoDeConexao = 10 * time.Second
)

// Rodar escuta até o contexto acabar, reconectando com espera crescente; quem chama é o dono da goroutine.
func (h *Hub) Rodar(ctx context.Context) {
	espera := h.esperaInicial
	for {
		conectou, err := h.escutar(ctx)
		if ctx.Err() != nil {
			return
		}
		if conectou {
			espera = h.esperaInicial
		}
		slog.WarnContext(ctx, "tempo real: LISTEN caiu, reconectando", "erro", err, "espera", espera)
		select {
		case <-ctx.Done():
			return
		case <-time.After(espera):
		}
		espera = min(2*espera, esperaMaxima)
	}
}

// escutar devolve conectou=true quando o LISTEN chegou a ficar de pé, para zerar a espera.
func (h *Hub) escutar(ctx context.Context) (conectou bool, err error) {
	ctxConexao, cancelar := context.WithTimeout(ctx, prazoDeConexao)
	defer cancelar()
	conn, err := pgx.ConnectConfig(ctxConexao, h.config)
	if err != nil {
		return false, fmt.Errorf("conectar: %w", err)
	}
	defer fechar(ctx, conn)
	if _, err := conn.Exec(ctxConexao, "LISTEN "+Canal); err != nil {
		return false, fmt.Errorf("listen: %w", err)
	}
	if h.jaEscutou {
		h.soltarTodas()
	}
	h.jaEscutou = true
	slog.InfoContext(ctx, "tempo real: escutando", "canal", Canal)
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return true, fmt.Errorf("esperar aviso: %w", err)
		}
		h.distribuir(n.Payload)
	}
}

func fechar(ctx context.Context, conn *pgx.Conn) {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancelar()
	if err := conn.Close(ctx); err != nil {
		slog.DebugContext(ctx, "tempo real: fechar conexão", "erro", err)
	}
}
