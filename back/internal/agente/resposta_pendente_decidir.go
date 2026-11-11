package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// EditarRespostaPendente troca o texto que vai sair; o original fica para medir a correção (spec 053, cenário 3).
func EditarRespostaPendente(ctx context.Context, b DBTX, tenant, conv pgtype.UUID, texto string) (RespostaPendente, error) {
	if n := len(linhas(texto)); n == 0 || n > maxEnvios {
		return RespostaPendente{}, ErrTextoDoRascunho
	}
	p, err := VerRespostaPendente(ctx, b, tenant, conv)
	if err != nil {
		return RespostaPendente{}, err
	}
	r, err := db.New(b).EditarRascunho(ctx, db.EditarRascunhoParams{
		TextoEditado: pgtype.Text{String: texto, Valid: true}, TenantID: tenant, ID: p.ID,
	})
	if errors.Is(err, pgx.ErrNoRows) { // decidido entre a leitura e a edição
		return RespostaPendente{}, ErrSemRespostaPendente
	}
	if err != nil {
		return RespostaPendente{}, fmt.Errorf("editar resposta pendente: %w", err)
	}
	return pendenteDe(r), nil
}

// DescartarRespostaPendente não envia nada; o cliente fica sem retorno, como com o agente desligado (cenário 4).
func DescartarRespostaPendente(ctx context.Context, b DBTX, tenant, conv, usuario pgtype.UUID) (RespostaPendente, error) {
	p, err := VerRespostaPendente(ctx, b, tenant, conv)
	if err != nil {
		return RespostaPendente{}, err
	}
	r, err := db.New(b).DescartarRascunho(ctx, db.DescartarRascunhoParams{DecididoPorID: usuario, TenantID: tenant, ID: p.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return RespostaPendente{}, ErrSemRespostaPendente
	}
	if err != nil {
		return RespostaPendente{}, fmt.Errorf("descartar resposta pendente: %w", err)
	}
	logDecidido(ctx, pendenteDe(r))
	return pendenteDe(r), nil
}

// logDecidido é o evento da métrica principal (% enviado sem edição), sem o texto da mensagem.
func logDecidido(ctx context.Context, p RespostaPendente) {
	slog.InfoContext(ctx, "agente.rascunho.decidido.v1", "conversa_id", p.ConversaID.String(), "turno_id", p.TurnoID.String(),
		"motivo", p.Estado)
}
