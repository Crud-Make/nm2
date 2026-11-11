package webhook

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// Avisos que vão no ultimoErro da resposta do reenvio (o contrato não tem campo próprio).
const (
	avisoDadosOriginais = "reenviada com os dados originais: o registro do evento não existe mais"
	avisoPausado        = "destino pausado: a entrega sai quando ele for reativado"
)

// Reenviar devolve a entrega à fila com o mesmo idEntrega e evento e os dados atuais (item 15).
func (m *Modulo) Reenviar(ctx context.Context, tenantID, id pgtype.UUID) (Entrega, error) {
	e, err := db.New(m.pool).EntregaWebhook(ctx, db.EntregaWebhookParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Entrega{}, ErrNaoEncontrado
	}
	if err != nil {
		return Entrega{}, fmt.Errorf("ler entrega: %w", err)
	}
	corpo, sumiu, err := m.corpoAtual(ctx, tenantID, e)
	if err != nil {
		return Entrega{}, err
	}
	mudou, err := m.reenfileirar(ctx, tenantID, id, corpo)
	if err != nil {
		return Entrega{}, err
	}
	r := Entrega{
		ID: e.ID, IDEntrega: e.IDEntrega, Evento: e.Evento, CriadaEm: e.CriadaEm.Time, EntregueEm: e.EntregueEm.Time,
		Status: mudou.Atual, Tentativas: int(e.Tentativas), UltimoStatusHTTP: int(e.UltimoStatusHttp.Int32), UltimoErro: e.UltimoErro.String,
	}
	switch {
	case mudou.Atual == "parada":
		r.UltimoErro = avisoPausado
	case sumiu:
		r.UltimoErro = avisoDadosOriginais
	}
	return r, nil
}

// reenfileirar troca o corpo com a linha travada; só a que sai de não-pendente para pendente ganha job,
// a pendente já tem o dela e a de destino pausado fica parada.
func (m *Modulo) reenfileirar(ctx context.Context, tenantID, id pgtype.UUID, corpo []byte) (db.ReenfileirarEntregaWebhookRow, error) {
	var mudou db.ReenfileirarEntregaWebhookRow
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		var err error
		mudou, err = db.New(tx).ReenfileirarEntregaWebhook(ctx, db.ReenfileirarEntregaWebhookParams{Corpo: corpo, TenantID: tenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrado // destino apagado no meio
		}
		if err != nil {
			return fmt.Errorf("reenfileirar: %w", err)
		}
		if mudou.Atual != "pendente" || mudou.Anterior == "pendente" {
			return nil
		}
		return enfileirar(ctx, tx, tenantID, []pgtype.UUID{id})
	})
	return mudou, err
}

// envelopeLido é o corpo gravado com os dados abertos, para o módulo dono atualizar.
type envelopeLido struct {
	Evento      Evento         `json:"evento"`
	IDEntrega   string         `json:"idEntrega"`
	AconteceuEm time.Time      `json:"aconteceuEm"`
	Dados       map[string]any `json:"dados"`
}

// corpoAtual relê os dados no módulo dono; registro sumido devolve o corpo gravado e sumiu = true.
func (m *Modulo) corpoAtual(ctx context.Context, tenantID pgtype.UUID, e db.EntregaWebhookRow) (corpo []byte, sumiu bool, err error) {
	recarregar, ok := m.recarregar[Evento(e.Evento)]
	if !ok {
		return e.Corpo, false, nil
	}
	var env envelopeLido
	if err := json.Unmarshal(e.Corpo, &env); err != nil {
		return nil, false, fmt.Errorf("ler corpo gravado: %w", err)
	}
	dados, err := recarregar(ctx, tenantID, env.Dados)
	if errors.Is(err, ErrDadoSumiu) {
		slog.InfoContext(ctx, "webhook_saida.reenvio_dados_originais", "tenant_id", tenantID.String(), "entrega_id", e.ID.String())
		return e.Corpo, true, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("reler dados de %s: %w", e.Evento, err)
	}
	env.Dados = dados
	if corpo, err = json.Marshal(env); err != nil {
		return nil, false, fmt.Errorf("montar corpo: %w", err)
	}
	return corpo, false, nil
}
