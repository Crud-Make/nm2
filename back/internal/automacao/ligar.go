package automacao

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// EventoAlterada avisa as outras telas do escritório que uma regra ligou ou pausou.
const EventoAlterada = "automacao.alterada.v1"

var eventoAlterada = eventos.Declarar(EventoAlterada)

// Ligar põe a regra para rodar; repetir não muda nada nem avisa de novo.
func (m *Modulo) Ligar(ctx context.Context, tenantID, usuarioID, id pgtype.UUID) (Regra, error) {
	return m.mudarAtiva(ctx, tenantID, usuarioID, id, true)
}

// Pausar para a regra na hora: execução que ainda espera o horário sai pulada (volta atrás da spec).
func (m *Modulo) Pausar(ctx context.Context, tenantID, usuarioID, id pgtype.UUID) (Regra, error) {
	return m.mudarAtiva(ctx, tenantID, usuarioID, id, false)
}

func (m *Modulo) mudarAtiva(ctx context.Context, tenantID, usuarioID, id pgtype.UUID, ativa bool) (Regra, error) {
	var mudou bool
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := q.MudarAtivaRegra(ctx, db.MudarAtivaRegraParams{Ativa: ativa, AlteradaPor: usuarioID, TenantID: tenantID, ID: id})
		if err != nil || n == 0 {
			return err
		}
		mudou = true
		if err := q.AvisarAutomacaoAlterada(ctx, db.AvisarAutomacaoAlteradaParams{TenantID: tenantID, AutomacaoID: id}); err != nil {
			return fmt.Errorf("avisar %s: %w", EventoAlterada, err)
		}
		slog.InfoContext(ctx, EventoAlterada, "tenant_id", tenantID.String(), "regra_id", id.String(), "ativa", ativa)
		// ligar e pausar se alternam na mesma regra: a chave leva o instante
		return eventos.Publicar(ctx, tx, tenantID, eventos.Evento{
			Nome: eventoAlterada, Chave: id.String() + "|" + time.Now().UTC().Format(time.RFC3339Nano),
			Dados: eventos.Dados{"automacaoId": id.String()},
		})
	})
	if err != nil {
		return Regra{}, fmt.Errorf("mudar regra: %w", err)
	}
	if mudou && ativa { // evento de medição da spec, só com ids, depois do commit
		slog.InfoContext(ctx, "automacao.regra_ligada", "tenant_id", tenantID.String(), "regra_id", id.String())
	}
	return m.Ver(ctx, tenantID, id)
}
