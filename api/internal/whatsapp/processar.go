package whatsapp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/whatsapp/internal/db"
)

const canal = "whatsapp"

// Processador é o worker do job whatsapp.processar.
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

// Cada item roda na própria transação e é idempotente: se um falhar, o job tenta de novo sem duplicar os outros.
func processar(ctx context.Context, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], webhookID string) error {
	var id pgtype.UUID
	if err := id.Scan(webhookID); err != nil {
		return river.JobCancel(fmt.Errorf("id do webhook inválido: %w", err))
	}
	w, err := db.New(pool).WebhookParaProcessar(ctx, id)
	if err != nil {
		return fmt.Errorf("buscar webhook: %w", err)
	}
	var n notificacao
	if err := json.Unmarshal(w.Corpo, &n); err != nil {
		return river.JobCancel(fmt.Errorf("corpo ilegível: %w", err))
	}
	for _, entrada := range n.Entry {
		for _, mudanca := range entrada.Changes {
			if err := processarValor(ctx, pool, fila, w, id, mudanca.Value); err != nil {
				return err
			}
		}
	}
	return nil
}

func processarValor(ctx context.Context, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], w db.WebhookParaProcessarRow, id pgtype.UUID, v valor) error {
	if v.Metadata.PhoneNumberID != w.PhoneNumberID {
		slog.ErrorContext(ctx, "webhook whatsapp em quarentena: número de outro canal", "webhook_id", id.String())
		motivo := pgtype.Text{String: "phone_number_id não pertence ao canal do token", Valid: true}
		if err := db.New(pool).PorEmQuarentena(ctx, db.PorEmQuarentenaParams{ID: id, Quarentena: motivo}); err != nil {
			return fmt.Errorf("pôr em quarentena: %w", err)
		}
		return nil
	}
	for _, bruta := range v.Messages {
		if err := registrarMensagem(ctx, pool, fila, w, v.Contacts, bruta); err != nil {
			return err
		}
	}
	for _, s := range v.Statuses {
		if err := registrarStatus(ctx, pool, w.TenantID, s); err != nil {
			return err
		}
	}
	return nil
}

// registrarMensagem grava na conversa do número que recebeu: o mesmo cliente em dois números são duas conversas.
func registrarMensagem(ctx context.Context, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], w db.WebhookParaProcessarRow, contatos []contatoMeta, bruta json.RawMessage) error {
	var m mensagemMeta
	if err := json.Unmarshal(bruta, &m); err != nil || m.ID == "" || m.From == "" {
		slog.WarnContext(ctx, "mensagem ignorada: campos obrigatórios ausentes; o corpo cru continua guardado")
		return nil
	}
	enviadaEm, err := m.enviadaEm()
	if err != nil {
		slog.WarnContext(ctx, "mensagem ignorada: timestamp ilegível; o corpo cru continua guardado", "erro", err)
		return nil
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		contatoID, err := contato.Garantir(ctx, tx, contato.Dados{
			TenantID: w.TenantID, Canal: canal, IDExterno: m.From, Nome: nomeDe(contatos, m.From), DaMeta: true,
		})
		if err != nil {
			return err
		}
		recebida := conversa.Mensagem{
			TenantID: w.TenantID, ContatoID: contatoID, Canal: canal, IDExterno: m.ID, CanalWhatsappID: w.CanalID,
			Tipo: m.tipo(), Previa: m.previa(), Conteudo: bruta, EnviadaEm: enviadaEm,
		}
		r, err := conversa.RegistrarRecebida(ctx, tx, recebida)
		if err != nil || !r.Nova {
			return err
		}
		if err := pararSePediu(ctx, tx, recebida, r, m.Text.Body); err != nil {
			return err
		}
		if err := agente.PedirTurno(ctx, tx, fila, w.TenantID, r.ConversaID); err != nil {
			return err
		}
		if md, ok := midiaRecebida(w.TenantID, r.MensagemID, bruta); ok {
			return midia.Receber(ctx, tx, fila, md)
		}
		return nil
	})
}

func registrarStatus(ctx context.Context, pool *pgxpool.Pool, tenantID pgtype.UUID, s statusMeta) error {
	novo, conhecido := statusDaMeta[s.Status]
	if !conhecido {
		slog.WarnContext(ctx, "status da Meta desconhecido ignorado", "status", s.Status)
		return nil
	}
	avanco := conversa.Avanco{TenantID: tenantID, Canal: canal, IDExterno: s.ID, Status: novo}
	if len(s.Errors) > 0 {
		avanco.ErroCodigo = s.Errors[0].Code
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		mudou, err := conversa.AvancarStatus(ctx, tx, avanco)
		if err == nil && !mudou {
			slog.DebugContext(ctx, "status sem efeito: mensagem desconhecida ou status antigo", "wamid", s.ID)
		}
		return err
	})
}

// pararSePediu trata o opt-out e, com o contato bloqueado, cancela o retorno combinado na mesma transação (spec 028).
func pararSePediu(ctx context.Context, tx pgx.Tx, m conversa.Mensagem, r conversa.Recebida, texto string) error {
	bloqueou, err := conversa.TratarOptOut(ctx, tx, m, r.MensagemID, texto)
	if err != nil || !bloqueou {
		return err
	}
	return agente.CancelarPorOptOut(ctx, tx, m.TenantID, r.ConversaID)
}
