package webhook

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// AutomacaoAcionada é o evento da ação "avisar outro sistema" (spec 018): vai só ao destino que a regra escolheu,
// por isso não está entre os eventos que o destino assina.
const AutomacaoAcionada Evento = "automacao.acionada"

// ErrDestinoPausado é o destino escolhido pela regra que está pausado: a ação não espera ele voltar.
var ErrDestinoPausado = errors.New("webhook: destino pausado")

// EmitirParaDestino grava, na transação de quem chama, a entrega do fato a um destino só e enfileira o job.
// Destino de outro escritório ou apagado dá ErrNaoEncontrado; repetir o mesmo fato não duplica a entrega.
func EmitirParaDestino(ctx context.Context, tx pgx.Tx, tenantID, destinoID pgtype.UUID, e Evento, f Fato) error {
	q := db.New(tx)
	d, err := q.DestinoWebhook(ctx, db.DestinoWebhookParams{TenantID: tenantID, ID: destinoID})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("destino do aviso: %w", err)
	}
	if !d.Ativo {
		return ErrDestinoPausado
	}
	lote, err := montarLote(e, []db.DestinosWebhookPorEventoRow{{ID: d.ID, Ativo: true}}, []Fato{f})
	if err != nil {
		return err
	}
	criadas, err := q.InserirEntregasWebhook(ctx, db.InserirEntregasWebhookParams{TenantID: tenantID, Evento: string(e), Lote: lote})
	if err != nil {
		return fmt.Errorf("gravar entrega: %w", err)
	}
	fila := make([]pgtype.UUID, 0, len(criadas))
	for _, c := range criadas {
		fila = append(fila, c.ID)
	}
	return enfileirar(ctx, tx, tenantID, fila)
}

// ExisteDestino diz se o destino é do escritório; a regra de automação só salva destino que existe.
func ExisteDestino(ctx context.Context, b db.DBTX, tenantID, destinoID pgtype.UUID) (bool, error) {
	_, err := db.New(b).DestinoWebhook(ctx, db.DestinoWebhookParams{TenantID: tenantID, ID: destinoID})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("destino do aviso: %w", err)
	}
	return true, nil
}
