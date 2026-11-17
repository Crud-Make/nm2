package orquestrador

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// RecusarProposta descarta a proposta aberta (botão Corrigir); repetir devolve a mesma, a aceita ou expirada é 409.
func (n *Interno) RecusarProposta(ctx context.Context, quem sessao.Identidade, id pgtype.UUID) (PropostaInterna, error) {
	var p db.PropostasAgenteInterno
	err := pgx.BeginFunc(ctx, n.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		atual, err := buscarInterna(ctx, q, quem, id)
		if err != nil {
			return err
		}
		switch atual.Status {
		case internaRecusada:
			p = atual
			return nil
		case internaAberta:
		default:
			return ErrPropostaFechada
		}
		p, err = q.RecusarPropostaInterna(ctx, db.RecusarPropostaInternaParams{TenantID: quem.TenantID, ID: id,
			UsuarioID: quem.UsuarioID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPropostaFechada
		}
		if err != nil {
			return fmt.Errorf("recusar proposta do agente interno: %w", err)
		}
		return publicarDecisaoInterna(ctx, tx, EventoPropostaRejeitada, p)
	})
	if err != nil {
		return PropostaInterna{}, err
	}
	return n.paraJSONInterna(ctx, p)
}

// publicarDecisaoInterna manda ao barramento só os ids da proposta decidida.
func publicarDecisaoInterna(ctx context.Context, tx pgx.Tx, nome eventos.Nome, p db.PropostasAgenteInterno) error {
	dados := eventos.Dados{"propostaId": p.ID.String(), "pedidoId": p.PedidoID.String(), "usuarioId": p.UsuarioID.String()}
	return eventos.Publicar(ctx, tx, p.TenantID, eventos.Evento{Nome: nome, Chave: p.ID.String(),
		Dados: dados.ComID("tarefaId", p.TarefaID)})
}
