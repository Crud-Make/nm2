package agente

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// EnviarRespostaPendente manda o rascunho pelo mesmo envio do agente (decisão 007), fora de transação, e só depois
// marca a decisão: o duplo clique envia uma vez só (chave <turno>:rascunho:<n>) e o segundo leva ErrRespostaDecidida.
// O turno represado vira respondido e o fechamento entra na fila, como no turno que envia direto (spec 053, cenário 2).
func (m *Modulo) EnviarRespostaPendente(ctx context.Context, fila *river.Client[pgx.Tx], tenant, conv, usuario pgtype.UUID) (RespostaPendente, error) {
	p, err := VerRespostaPendente(ctx, m.pool, tenant, conv)
	if err != nil {
		return RespostaPendente{}, err
	}
	for i, texto := range p.mensagens() {
		_, err := m.turno.Conversas.EnviarDoAgente(ctx, conversa.PedidoDoAgente{
			Tenant: tenant, Conversa: conv, Chave: chaveDoTurno(p.TurnoID, "rascunho:"+strconv.Itoa(i)), Texto: texto,
		})
		if err != nil {
			return RespostaPendente{}, fmt.Errorf("enviar resposta pendente: %w", err)
		}
	}
	var r db.RespostasPendente
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		r, err = q.MarcarRascunhoEnviado(ctx, db.MarcarRascunhoEnviadoParams{DecididoPorID: usuario, TenantID: tenant, ID: p.ID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRespostaDecidida
		}
		if err != nil {
			return fmt.Errorf("marcar resposta enviada: %w", err)
		}
		if _, err := q.MarcarTurnoRespondido(ctx, db.MarcarTurnoRespondidoParams{TenantID: tenant, ID: p.TurnoID}); err != nil {
			return fmt.Errorf("marcar turno respondido: %w", err)
		}
		if _, err := fila.InsertTx(ctx, tx, FechamentoArgs{TenantID: tenant.String(), ConversaID: conv.String()}, nil); err != nil {
			return fmt.Errorf("enfileirar fechamento: %w", err)
		}
		return nil
	})
	if err != nil {
		return RespostaPendente{}, err
	}
	logDecidido(ctx, pendenteDe(r))
	return pendenteDe(r), nil
}
