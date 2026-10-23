package midia

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/midia/internal/db"
)

// BaixarArgs aponta a mídia pela mensagem; o job relê a linha para saber o id da Meta e o estado.
type BaixarArgs struct {
	TenantID   string    `json:"tenant_id"`
	MensagemID string    `json:"mensagem_id"`
	Canal      string    `json:"canal"`
	RecebidaEm time.Time `json:"recebida_em"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (BaixarArgs) Kind() string { return "midia.baixar" }

// Receber grava a mídia como baixando e enfileira o download na mesma transação (spec 005, cenário 17).
// Roda dentro do worker que processa o webhook: é de lá que vem o cliente da fila.
func Receber(ctx context.Context, tx pgx.Tx, r Recebida) error {
	mime := r.Mime
	if mime == "" {
		mime = "application/octet-stream" // o Instagram não diz; o download grava o real
	}
	_, err := db.New(tx).InserirMidia(ctx, db.InserirMidiaParams{
		TenantID: r.TenantID, MensagemID: r.MensagemID, Mime: mime,
		NomeArquivo: pgtype.Text{String: nomeSeguro(r.NomeArquivo), Valid: r.NomeArquivo != ""},
		Legenda:     r.Legenda, Voz: r.Voz,
		IDMeta: pgtype.Text{String: r.Origem, Valid: true}, Estado: estadoBaixando,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // reentrega do webhook: a mídia já está registrada
	}
	if err != nil {
		return fmt.Errorf("registrar mídia recebida: %w", err)
	}
	fila, err := river.ClientFromContextSafely[pgx.Tx](ctx)
	if err != nil {
		return fmt.Errorf("fila fora do worker: %w", err)
	}
	args := BaixarArgs{TenantID: r.TenantID.String(), MensagemID: r.MensagemID.String(), Canal: r.Canal, RecebidaEm: time.Now()}
	if _, err := fila.InsertTx(ctx, tx, args, nil); err != nil {
		return fmt.Errorf("enfileirar download: %w", err)
	}
	return nil
}
