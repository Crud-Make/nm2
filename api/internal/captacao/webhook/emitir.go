package webhook

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/captacao/internal/db"
)

// envelope é o corpo enviado: {evento, idEntrega, aconteceuEm, dados}.
type envelope struct {
	Evento      Evento    `json:"evento"`
	IDEntrega   string    `json:"idEntrega"`
	AconteceuEm time.Time `json:"aconteceuEm"`
	Dados       any       `json:"dados"`
}

// Emitir grava, na transação de quem gerou o fato, uma entrega e um job por destino que assina o evento.
// chave identifica o fato (id da mensagem, da reunião...): repetir o mesmo fato não duplica a entrega.
// dados só leva campo público (spec 017, item 8): nunca tenant, id de usuário, nota interna ou consentimento.
func Emitir(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, e Evento, chave string, dados any) error {
	q := db.New(tx)
	destinos, err := q.DestinosWebhookPorEvento(ctx, db.DestinosWebhookPorEventoParams{TenantID: tenantID, Evento: string(e)})
	if err != nil {
		return fmt.Errorf("destinos do evento %s: %w", e, err)
	}
	var fila []pgtype.UUID
	agora := time.Now().UTC()
	for _, d := range destinos {
		id := idEntrega(d.ID, e, chave)
		corpo, err := json.Marshal(envelope{Evento: e, IDEntrega: id.String(), AconteceuEm: agora, Dados: dados})
		if err != nil {
			return fmt.Errorf("montar corpo: %w", err)
		}
		status := "pendente"
		if !d.Ativo {
			status = "parada"
		}
		entrega, err := q.InserirEntregaWebhook(ctx, db.InserirEntregaWebhookParams{
			TenantID: tenantID, DestinoID: d.ID, IDEntrega: id, Evento: string(e), Corpo: corpo, Status: status,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			continue // o mesmo fato já gerou esta entrega
		}
		if err != nil {
			return fmt.Errorf("gravar entrega: %w", err)
		}
		if d.Ativo {
			fila = append(fila, entrega)
		}
	}
	return enfileirar(ctx, tx, tenantID, fila)
}

// idEntrega é determinístico por destino, evento e fato: um UUID v8 tirado do SHA-256 dos três.
func idEntrega(destino pgtype.UUID, e Evento, chave string) pgtype.UUID {
	h := sha256.Sum256([]byte(destino.String() + "|" + string(e) + "|" + chave))
	var id pgtype.UUID
	copy(id.Bytes[:], h[:16])
	id.Bytes[6] = id.Bytes[6]&0x0f | 0x80
	id.Bytes[8] = id.Bytes[8]&0x3f | 0x80
	id.Valid = true
	return id
}

// enfileirar põe um job por entrega na mesma transação: só roda depois do commit e some no rollback.
func enfileirar(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, entregas []pgtype.UUID) error {
	if len(entregas) == 0 {
		return nil
	}
	cliente, err := fila()
	if err != nil {
		return fmt.Errorf("cliente da fila: %w", err)
	}
	params := make([]river.InsertManyParams, len(entregas))
	for i, id := range entregas {
		params[i] = river.InsertManyParams{Args: EntregarArgs{TenantID: tenantID.String(), EntregaID: id.String()}}
	}
	if _, err := cliente.InsertManyTx(ctx, tx, params); err != nil {
		return fmt.Errorf("enfileirar entregas: %w", err)
	}
	return nil
}
