package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// textoMaximo é o do corpo de atualizar; o motivo de fechar vai até motivoFecharMaximo.
const (
	textoMaximo        = 4000
	motivoFecharMaximo = 1000
)

// PedidoMudanca é quem muda qual consulta e com qual texto: usuário inválido é o agente.
type PedidoMudanca struct {
	Tenant, Consulta, Usuario pgtype.UUID
	Texto                     string
}

// AtualizarConsulta leva à equipe o que o cliente respondeu: aguardando_cliente volta a aguardando_equipe,
// com o evento e o aviso na mesma transação (cenário 8).
func AtualizarConsulta(ctx context.Context, pool *pgxpool.Pool, p PedidoMudanca) (Consulta, error) {
	if p.Texto == "" || utf8.RuneCountInString(p.Texto) > textoMaximo {
		return Consulta{}, &ErroCampo{"texto", "informe o que o cliente trouxe, até 4000 caracteres"}
	}
	c, err := transicionar(ctx, pool, p, EventoAtualizada, func(q *db.Queries) (db.Consulta, error) {
		return q.AtualizarConsulta(ctx, db.AtualizarConsultaParams{TenantID: p.Tenant, ID: p.Consulta})
	})
	if err != nil {
		return Consulta{}, err
	}
	slog.InfoContext(ctx, EventoConsultaAtualizada, "tenant_id", p.Tenant.String(), "consulta_id", p.Consulta.String(),
		"por", quemFez(p.Usuario))
	return c, nil
}

// transicionar confere a consulta no escritório (404), aplica o UPDATE condicional (sem linha = 409) e grava o evento.
// Na volta a aguardar a equipe, abre o aviso; ao fechar, resolve.
func transicionar(ctx context.Context, pool *pgxpool.Pool, p PedidoMudanca, tipo string,
	mudar func(*db.Queries) (db.Consulta, error)) (Consulta, error) {
	var out Consulta
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if _, err := q.VerConsulta(ctx, db.VerConsultaParams{TenantID: p.Tenant, ID: p.Consulta}); errors.Is(err, pgx.ErrNoRows) {
			return ErrConsultaNaoEncontrada
		} else if err != nil {
			return fmt.Errorf("ver consulta: %w", err)
		}
		c, err := mudar(q)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConsultaForaDoEstado
		}
		if err != nil {
			return fmt.Errorf("mudar consulta: %w", err)
		}
		if err := registrar(ctx, q, c, tipo, quemMudou(p.Usuario), p.Usuario, p.Texto); err != nil {
			return err
		}
		if err := avisoDaTransicao(ctx, tx, c); err != nil {
			return err
		}
		out, err = consultaComEventos(ctx, q, c)
		return err
	})
	return out, err
}

func quemMudou(usuario pgtype.UUID) string {
	if usuario.Valid {
		return QuemEquipe
	}
	return QuemAgente
}
