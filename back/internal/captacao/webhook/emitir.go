package webhook

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
)

// envelope é o corpo enviado: {evento, idEntrega, aconteceuEm, dados}.
type envelope struct {
	Evento      Evento    `json:"evento"`
	IDEntrega   string    `json:"idEntrega"`
	AconteceuEm time.Time `json:"aconteceuEm"`
	Dados       any       `json:"dados"`
}

// Fato é uma ocorrência do evento: Chave identifica o fato (id da mensagem, da reunião...) e Dados vão no corpo.
// Dados só leva campo público (spec 017, item 8): nunca tenant, id de usuário, nota interna ou consentimento.
type Fato struct {
	Chave string
	Dados any
}

// itemDoLote é uma linha do insert em lote (jsonb_to_recordset).
type itemDoLote struct {
	DestinoID pgtype.UUID     `json:"destino_id"`
	IDEntrega pgtype.UUID     `json:"id_entrega"`
	Corpo     json.RawMessage `json:"corpo"`
	Status    string          `json:"status"`
}

// Emitir grava, na transação de quem gerou os fatos, uma entrega por destino e fato, num insert só, e os jobs juntos.
// Repetir o mesmo fato não duplica a entrega.
func Emitir(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, e Evento, fatos ...Fato) error {
	q := db.New(tx)
	destinos, err := q.DestinosWebhookPorEvento(ctx, db.DestinosWebhookPorEventoParams{TenantID: tenantID, Evento: string(e)})
	if err != nil {
		return fmt.Errorf("destinos do evento %s: %w", e, err)
	}
	if len(destinos) == 0 || len(fatos) == 0 {
		return nil
	}
	lote, err := montarLote(e, destinos, fatos)
	if err != nil {
		return err
	}
	criadas, err := q.InserirEntregasWebhook(ctx, db.InserirEntregasWebhookParams{TenantID: tenantID, Evento: string(e), Lote: lote})
	if err != nil {
		return fmt.Errorf("gravar entregas: %w", err)
	}
	var fila []pgtype.UUID
	for _, c := range criadas {
		if c.Status == "pendente" {
			fila = append(fila, c.ID)
		}
	}
	return enfileirar(ctx, tx, tenantID, fila)
}

// montarLote cruza destinos e fatos; destino pausado recebe a entrega já parada, que sai ao reativar.
func montarLote(e Evento, destinos []db.DestinosWebhookPorEventoRow, fatos []Fato) ([]byte, error) {
	agora := time.Now().UTC()
	itens := make([]itemDoLote, 0, len(destinos)*len(fatos))
	for _, d := range destinos {
		status := "pendente"
		if !d.Ativo {
			status = "parada"
		}
		for _, f := range fatos {
			id := idEntrega(d.ID, e, f.Chave)
			corpo, err := json.Marshal(envelope{Evento: e, IDEntrega: id.String(), AconteceuEm: agora, Dados: f.Dados})
			if err != nil {
				return nil, fmt.Errorf("montar corpo: %w", err)
			}
			itens = append(itens, itemDoLote{DestinoID: d.ID, IDEntrega: id, Corpo: corpo, Status: status})
		}
	}
	lote, err := json.Marshal(itens)
	if err != nil {
		return nil, fmt.Errorf("montar lote: %w", err)
	}
	return lote, nil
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
