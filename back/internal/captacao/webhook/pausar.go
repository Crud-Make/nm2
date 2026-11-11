package webhook

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// segredos decifra o atual e, nas 24 h depois da troca, o anterior; ilegível não envia (item 12).
func (m *Modulo) segredos(tenantID pgtype.UUID, d db.DestinoWebhookRow) ([][]byte, error) {
	atual, err := m.cifra.Decifrar(d.SegredoCifrado, tenantID.Bytes[:])
	if err != nil {
		return nil, fmt.Errorf("decifrar segredo: %w", err)
	}
	segredos := [][]byte{atual}
	if d.SegredoAnteriorCifrado != nil {
		anterior, err := m.cifra.Decifrar(d.SegredoAnteriorCifrado, tenantID.Bytes[:])
		if err != nil {
			return nil, fmt.Errorf("decifrar segredo anterior: %w", err)
		}
		segredos = append(segredos, anterior)
	}
	return segredos, nil
}

// pausar para o destino e abre o aviso na mesma transação (segredo ilegível).
func (m *Modulo) pausar(ctx context.Context, tenantID, id pgtype.UUID, nome, motivo string) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		n, err := db.New(tx).PausarDestinoWebhook(ctx, db.PausarDestinoWebhookParams{
			Motivo: pgtype.Text{String: motivo, Valid: true}, TenantID: tenantID, ID: id,
		})
		if err != nil {
			return fmt.Errorf("pausar destino: %w", err)
		}
		if n == 0 {
			return nil
		}
		return avisarPausa(ctx, tx, tenantID, id, nome, motivo)
	})
}

// pausarSeFalhando pausa o destino que está há 24 h só com falha (item 13); a query devolve linha uma vez só.
func (m *Modulo) pausarSeFalhando(ctx context.Context, tenantID, id pgtype.UUID, ultimoErro string) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		motivo := "24 h sem entregar; último erro: " + ultimoErro
		d, err := db.New(tx).PausarDestinoSoComFalha(ctx, db.PausarDestinoSoComFalhaParams{
			Motivo: pgtype.Text{String: motivo, Valid: true}, TenantID: tenantID, ID: id,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("pausar destino falhando: %w", err)
		}
		return avisarPausa(ctx, tx, tenantID, d.ID, d.Nome, motivo)
	})
}

func avisarPausa(ctx context.Context, tx pgx.Tx, tenantID, id pgtype.UUID, nome, motivo string) error {
	slog.InfoContext(ctx, "webhook_saida.destino_pausado", "tenant_id", tenantID.String(), "destino_id", id.String())
	return aviso.Abrir(ctx, tx, aviso.Novo{
		TenantID: tenantID, Tipo: aviso.WebhookPausado, Gravidade: aviso.Atencao,
		Titulo: "Envio para " + nome + " pausado", Corpo: motivo, RefTipo: "destino_webhook", RefID: id,
	})
}
