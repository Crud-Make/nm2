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

	"github.com/Crud-Make/nm2/api/internal/captacao/internal/db"
)

// avisoDadosOriginais vai no ultimoErro da resposta quando o registro do evento sumiu.
const avisoDadosOriginais = "reenviada com os dados originais: o registro do evento não existe mais"

// Reenviar devolve a entrega à fila com o mesmo idEntrega e evento e os dados atuais (item 15);
// a ainda pendente reaproveita o job que já existe.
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
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		n, err := db.New(tx).ReenfileirarEntregaWebhook(ctx, db.ReenfileirarEntregaWebhookParams{Corpo: corpo, TenantID: tenantID, ID: id})
		if err != nil {
			return fmt.Errorf("reenfileirar: %w", err)
		}
		if n == 0 {
			return ErrNaoEncontrado // destino apagado no meio
		}
		if e.Status == "pendente" {
			return nil // o job dela ainda está na fila e manda o corpo novo
		}
		return enfileirar(ctx, tx, tenantID, []pgtype.UUID{id})
	})
	if err != nil {
		return Entrega{}, err
	}
	r := Entrega{
		ID: e.ID, IDEntrega: e.IDEntrega, Evento: e.Evento, CriadaEm: e.CriadaEm.Time, EntregueEm: e.EntregueEm.Time,
		Status: "pendente", Tentativas: int(e.Tentativas), UltimoStatusHTTP: int(e.UltimoStatusHttp.Int32), UltimoErro: e.UltimoErro.String,
	}
	if sumiu {
		r.UltimoErro = avisoDadosOriginais
	}
	return r, nil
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
