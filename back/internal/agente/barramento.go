package agente

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Eventos do retorno e da consulta que vão ao barramento (spec 043-B), na transação da mudança; o log continua.
var (
	eventoRetornoAgendado  = eventos.Declarar(EventoRetornoAgendado)
	eventoRetornoCancelado = eventos.Declarar(EventoRetornoCancelado)
	eventoConsultaPorTipo  = map[string]eventos.Nome{
		EventoAberta:     eventos.Declarar(EventoConsultaAberta),
		EventoAtualizada: eventos.Declarar(EventoConsultaAtualizada),
		EventoFechada:    eventos.Declarar(EventoConsultaFechada),
	}
)

// publicarRetornoAgendado: remarcar é agendar de novo (A→B→A publica os três), então a chave é o retorno com o
// atualizado_em que o agendar e o remarcar gravam.
func publicarRetornoAgendado(ctx context.Context, tx pgx.Tx, r db.Retorno) error {
	return eventos.Publicar(ctx, tx, r.TenantID, eventos.Evento{
		Nome: eventoRetornoAgendado, Chave: r.ID.String() + "|" + r.AtualizadoEm.Time.UTC().Format(time.RFC3339Nano),
		Dados: eventos.Dados{"retornoId": r.ID.String(), "conversaId": r.ConversaID.String()},
	})
}

// publicarRetornoCancelado: o retorno cancela uma vez só, então a chave é o id dele.
func publicarRetornoCancelado(ctx context.Context, tx pgx.Tx, tenant, conv, retorno pgtype.UUID) error {
	return eventos.Publicar(ctx, tx, tenant, eventos.Evento{
		Nome: eventoRetornoCancelado, Chave: retorno.String(),
		Dados: eventos.Dados{"retornoId": retorno.String(), "conversaId": conv.String()},
	})
}

// publicarConsulta publica a mudança da consulta que tem evento no contrato (aberta, atualizada, fechada); a chave
// é a linha de eventos_consulta, uma por mudança.
func publicarConsulta(ctx context.Context, tx pgx.Tx, tipo, chave string, tenant, consulta, conv pgtype.UUID) error {
	nome, ok := eventoConsultaPorTipo[tipo]
	if !ok {
		return nil
	}
	return eventos.Publicar(ctx, tx, tenant, eventos.Evento{
		Nome: nome, Chave: chave, Dados: eventos.Dados{"consultaId": consulta.String(), "conversaId": conv.String()},
	})
}
