package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// PedidoRetorno é quem agenda, em qual conversa: usuário inválido é o agente (a ferramenta e a rota são o mesmo caso de uso).
type PedidoRetorno struct {
	Tenant, Conversa, Usuario pgtype.UUID
	Novo                      NovoRetorno
}

// AgendarRetorno grava o retorno e o job do disparo na mesma transação (cenários 1 a 3).
func AgendarRetorno(ctx context.Context, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], p PedidoRetorno, agora time.Time) (Retorno, error) {
	var r db.Retorno
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := conversaValida(ctx, tx, p, agora); err != nil {
			return err
		}
		q := db.New(tx)
		var err error
		r, err = q.AgendarRetorno(ctx, db.AgendarRetornoParams{
			TenantID: p.Tenant, ConversaID: p.Conversa, Motivo: p.Novo.Motivo, Prometido: p.Novo.Prometido,
			ParaQuando: momento(p.Novo.ParaQuando), AgendadoPorUsuario: p.Usuario,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return jaTem(ctx, q, p)
		}
		if err != nil {
			return fmt.Errorf("agendar retorno: %w", err)
		}
		return enfileirarDisparo(ctx, tx, fila, r)
	})
	if err != nil {
		return Retorno{}, err
	}
	logAgendado(ctx, r, p.Usuario)
	return retornoDe(r), nil
}

// RemarcarRetorno muda o retorno vivo e agenda outro disparo; o job antigo morre quieto pela data (cenário 3).
func RemarcarRetorno(ctx context.Context, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], p PedidoRetorno, agora time.Time) (Retorno, error) {
	var r db.Retorno
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := conversaValida(ctx, tx, p, agora); err != nil {
			return err
		}
		var err error
		r, err = db.New(tx).RemarcarRetorno(ctx, db.RemarcarRetornoParams{
			Motivo: p.Novo.Motivo, Prometido: p.Novo.Prometido, ParaQuando: momento(p.Novo.ParaQuando),
			TenantID: p.Tenant, ConversaID: p.Conversa,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSemRetorno
		}
		if err != nil {
			return fmt.Errorf("remarcar retorno: %w", err)
		}
		return enfileirarDisparo(ctx, tx, fila, r)
	})
	if err != nil {
		return Retorno{}, err
	}
	logAgendado(ctx, r, p.Usuario)
	return retornoDe(r), nil
}

// conversaValida confere primeiro a conversa (a de outro escritório dá 404 antes de olhar o corpo) e depois o pedido.
func conversaValida(ctx context.Context, tx pgx.Tx, p PedidoRetorno, agora time.Time) error {
	if err := conversaDoTenant(ctx, tx, p.Tenant, p.Conversa); err != nil {
		return err
	}
	if err := naoPerdido(ctx, tx, p.Tenant, p.Conversa); err != nil {
		return err
	}
	return p.Novo.validar(agora)
}

// conversaDoTenant: a FK de retornos é só no id da conversa, então o tenant é conferido aqui.
func conversaDoTenant(ctx context.Context, b DBTX, tenant, conv pgtype.UUID) error {
	_, err := conversa.AtendimentoDe(ctx, b, tenant, conv)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return ErrConversaNaoEncontrada
	}
	return err
}

// jaTem lê a data do vivo para a recusa ensinar ao modelo (cenário 3).
func jaTem(ctx context.Context, q *db.Queries, p PedidoRetorno) error {
	vivo, err := q.VerRetornoVivo(ctx, db.VerRetornoVivoParams{TenantID: p.Tenant, ConversaID: p.Conversa})
	if err != nil {
		return fmt.Errorf("ler retorno vivo: %w", err)
	}
	return &JaTemRetornoError{ParaQuando: vivo.ParaQuando.Time}
}

// enfileirarDisparo põe o job na hora do retorno e publica o retorno.agendado.v1; ParaQuando no job deixa o de uma
// data antiga sem efeito.
func enfileirarDisparo(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], r db.Retorno) error {
	args := RetornoArgs{
		TenantID: r.TenantID.String(), ConversaID: r.ConversaID.String(), RetornoID: r.ID.String(), ParaQuando: r.ParaQuando.Time,
	}
	if _, err := fila.InsertTx(ctx, tx, args, &river.InsertOpts{ScheduledAt: r.ParaQuando.Time}); err != nil {
		return fmt.Errorf("agendar disparo do retorno: %w", err)
	}
	return publicarRetornoAgendado(ctx, tx, r)
}

func logAgendado(ctx context.Context, r db.Retorno, usuario pgtype.UUID) {
	slog.InfoContext(ctx, EventoRetornoAgendado, "tenant_id", r.TenantID.String(), "conversa_id", r.ConversaID.String(),
		"retorno_id", r.ID.String(), "por", quemFez(usuario))
}

// momento é o timestamptz com a precisão do Postgres: a data lida de volta é igual à do job.
func momento(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.Truncate(time.Microsecond), Valid: true}
}
