package agenda

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agenda/internal/db"
	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/captacao/webhook"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// Eventos da reunião no barramento (spec 043), pelo evento do webhook que o caso de uso já usa.
var (
	EventoReuniaoMarcada    = eventos.Declarar(EventoMarcada)
	EventoReuniaoDesmarcada = eventos.Declarar(EventoDesmarcada)
	publicadoDa             = map[webhook.Evento]eventos.Nome{webhook.ReuniaoMarcada: EventoReuniaoMarcada, webhook.ReuniaoDesmarcada: EventoReuniaoDesmarcada}
)

// Automações e webhook de saída assinam na transação, aqui e não no main, porque os testes das specs 017 e 018
// rodam sem o main e têm de continuar iguais (spec 043, cenários 3 e 5).
func init() {
	eventos.AssinarNaTransacao(EventoReuniaoMarcada, "automacao", gatilho.Assinante(gatilho.ReuniaoMarcada))
	eventos.AssinarNaTransacao(EventoReuniaoMarcada, "webhook", webhook.Assinante(webhook.ReuniaoMarcada))
	eventos.AssinarNaTransacao(EventoReuniaoDesmarcada, "automacao", gatilho.Assinante(gatilho.ReuniaoDesmarcada))
	eventos.AssinarNaTransacao(EventoReuniaoDesmarcada, "webhook", webhook.Assinante(webhook.ReuniaoDesmarcada))
}

// emitirReuniao publica a reunião; o Extra leva aos webhooks (spec 017) só dado público.
func emitirReuniao(ctx context.Context, tx pgx.Tx, e webhook.Evento, r db.Reunio) error {
	dados := eventos.Dados{"reuniaoId": r.ID.String()}.ComID("conversaId", r.ConversaID)
	return eventos.Publicar(ctx, tx, r.TenantID, eventos.Evento{Nome: publicadoDa[e], Chave: r.ID.String(), Dados: dados, Extra: dadosDaReuniao(r)})
}

func dadosDaReuniao(r db.Reunio) map[string]any {
	return map[string]any{
		"reuniaoId": r.ID.String(), "conversaId": r.ConversaID.String(), "inicio": r.Inicio.Time, "fim": r.Fim.Time, "link": r.Link,
	}
}

// RecarregarParaWebhook relê a reunião pelo reuniaoId guardado (reenviar, spec 017 item 15).
func RecarregarParaWebhook(ctx context.Context, pool *pgxpool.Pool, tenantID pgtype.UUID, dados map[string]any) (map[string]any, error) {
	var id pgtype.UUID
	if s, _ := dados["reuniaoId"].(string); id.Scan(s) != nil {
		return nil, webhook.ErrDadoSumiu
	}
	r, err := db.New(pool).BuscarReuniao(ctx, db.BuscarReuniaoParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, webhook.ErrDadoSumiu
	}
	if err != nil {
		return nil, fmt.Errorf("reler reunião: %w", err)
	}
	return dadosDaReuniao(r), nil
}
