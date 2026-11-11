package agente

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// PedirTurno agenda o turno da conversa na transação da mensagem nova (cenário 1), só com o Atendimento ligado e a
// conversa com a IA. Com um turno da conversa ainda esperando, a mensagem vai junto nele: a janela de 8 s conta do
// 1º job e não desliza (cenário 2). Um turno já rodando ou repetindo não segura a mensagem nova: ela ganha o
// próprio job, que espera a trava da conversa.
func PedirTurno(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], tenant, conv pgtype.UUID) error {
	pode, err := podePedir(ctx, tx, tenant, conv)
	if err != nil || !pode {
		return err
	}
	marca, err := json.Marshal(map[string]string{"conversa": conv.String()})
	if err != nil {
		return fmt.Errorf("marca do turno: %w", err)
	}
	espera := river.NewJobListParams().First(1).Kinds(TurnoArgs{}.Kind()).Metadata(string(marca)).
		States(rivertype.JobStateAvailable, rivertype.JobStateScheduled)
	esperando, err := fila.JobListTx(ctx, tx, espera)
	if err != nil {
		return fmt.Errorf("procurar turno esperando: %w", err)
	}
	if len(esperando.Jobs) > 0 {
		return nil
	}
	args := TurnoArgs{TenantID: tenant.String(), ConversaID: conv.String()}
	opts := &river.InsertOpts{MaxAttempts: tentativas, Metadata: marca, ScheduledAt: time.Now().Add(agrupar)}
	if _, err := fila.InsertTx(ctx, tx, args, opts); err != nil {
		return fmt.Errorf("agendar turno: %w", err)
	}
	return nil
}

func podePedir(ctx context.Context, tx pgx.Tx, tenant, conv pgtype.UUID) (bool, error) {
	ligado, err := db.New(tx).AtendimentoLigado(ctx, tenant)
	if err != nil {
		return false, fmt.Errorf("atendimento ligado: %w", err)
	}
	if !ligado {
		return false, nil
	}
	atendimento, err := conversa.AtendimentoDe(ctx, tx, tenant, conv)
	if err != nil {
		return false, err
	}
	return atendimento == "ia", nil
}
