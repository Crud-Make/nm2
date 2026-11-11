package instagram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/agente"
	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/instagram/internal/db"
	"github.com/Crud-Make/nm2/back/internal/midia"
)

// Processador é o worker do job instagram.processar.
type Processador struct {
	river.WorkerDefaults[ProcessarArgs]
	pool *pgxpool.Pool
}

// NewProcessador recebe o pool porque cada item abre a própria transação.
func NewProcessador(pool *pgxpool.Pool) *Processador {
	return &Processador{pool: pool}
}

// Work atende a interface do River; o trabalho de verdade fica em processar, testável sem a fila.
func (p *Processador) Work(ctx context.Context, job *river.Job[ProcessarArgs]) error {
	return processar(ctx, p.pool, river.ClientFromContext[pgx.Tx](ctx), job.Args.WebhookID)
}

// O corpo traz contas de escritórios diferentes: o tenant sai de cada entry, depois da assinatura já conferida.
func processar(ctx context.Context, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], webhookID string) error {
	var id pgtype.UUID
	if err := id.Scan(webhookID); err != nil {
		return river.JobCancel(fmt.Errorf("id do webhook inválido: %w", err))
	}
	q := db.New(pool)
	corpo, err := q.WebhookParaProcessar(ctx, id)
	if err != nil {
		return fmt.Errorf("buscar webhook: %w", err)
	}
	var n notificacao
	if err := json.Unmarshal(corpo, &n); err != nil {
		return river.JobCancel(fmt.Errorf("corpo ilegível: %w", err))
	}
	for _, entrada := range n.Entry {
		tenantID, err := q.TenantDaConta(ctx, entrada.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			slog.ErrorContext(ctx, "webhook instagram em quarentena: conta sem canal", "webhook_id", webhookID)
			if err := q.AnotarQuarentena(ctx, db.AnotarQuarentenaParams{ID: id, Motivo: "conta " + entrada.ID + " sem canal"}); err != nil {
				return fmt.Errorf("anotar quarentena: %w", err)
			}
			continue
		}
		if err != nil {
			return fmt.Errorf("buscar canal: %w", err)
		}
		for _, e := range entrada.Messaging {
			if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return aplicar(ctx, tx, fila, tenantID, e) }); err != nil {
				return err
			}
		}
	}
	return nil
}

func aplicar(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], tenantID pgtype.UUID, e evento) error {
	switch {
	case e.Reaction != nil:
		emoji := e.Reaction.Emoji
		if e.Reaction.Action == "unreact" {
			emoji = ""
		}
		return conversa.Reagir(ctx, tx, conversa.Ref{TenantID: tenantID, Canal: canal, IDExterno: e.Reaction.Mid}, emoji)
	case e.Read != nil:
		return conversa.MarcarLidasAte(ctx, tx, conversa.Ref{TenantID: tenantID, Canal: canal, IDExterno: e.Read.Mid})
	case e.Message != nil:
		return registrarMensagem(ctx, tx, fila, tenantID, e)
	}
	return nil
}

func registrarMensagem(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], tenantID pgtype.UUID, e evento) error {
	var m mensagemMeta
	if err := json.Unmarshal(e.Message, &m); err != nil || m.Mid == "" {
		slog.WarnContext(ctx, "mensagem do instagram ignorada: campos obrigatórios ausentes; o corpo cru continua guardado")
		return nil
	}
	if m.IsDeleted {
		return conversa.ApagarConteudo(ctx, tx, conversa.Ref{TenantID: tenantID, Canal: canal, IDExterno: m.Mid})
	}
	cliente := e.Sender.ID
	if m.IsEcho {
		cliente = e.Recipient.ID
	}
	contatoID, err := contato.Garantir(ctx, tx, contato.Dados{TenantID: tenantID, Canal: canal, IDExterno: cliente})
	if err != nil {
		return err
	}
	dados := conversa.Mensagem{
		TenantID: tenantID, ContatoID: contatoID, Canal: canal, IDExterno: m.Mid,
		Tipo: m.tipo(), Previa: m.previa(), Conteudo: e.Message, EnviadaEm: time.UnixMilli(e.Timestamp).UTC(),
	}
	if m.IsEcho {
		return conversa.RegistrarSaida(ctx, tx, dados)
	}
	r, err := conversa.RegistrarRecebida(ctx, tx, dados)
	if err != nil || !r.Nova {
		return err
	}
	if err := pararSePediu(ctx, tx, dados, r, m.Text); err != nil {
		return err
	}
	if err := agente.PedirTurno(ctx, tx, fila, tenantID, r.ConversaID); err != nil {
		return err
	}
	if md, ok := midiaRecebida(tenantID, r.MensagemID, e.Message); ok {
		return midia.Receber(ctx, tx, fila, md)
	}
	return nil
}

// pararSePediu trata o opt-out e, com o contato bloqueado, cancela o retorno combinado na mesma transação (spec 028).
func pararSePediu(ctx context.Context, tx pgx.Tx, m conversa.Mensagem, r conversa.Recebida, texto string) error {
	bloqueou, err := conversa.TratarOptOut(ctx, tx, m, r.MensagemID, texto)
	if err != nil || !bloqueou {
		return err
	}
	return agente.CancelarPorOptOut(ctx, tx, m.TenantID, r.ConversaID)
}
