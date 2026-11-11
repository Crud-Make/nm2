package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// Status de uma mensagem enviada; a ordem de avanço está na query AvancarStatus.
type Status string

// Os valores são os mesmos gravados na coluna status de mensagens.
const (
	Enviando Status = "enviando"
	Enviada  Status = "enviada"
	Entregue Status = "entregue"
	Lida     Status = "lida"
	Tocada   Status = "tocada" // nota de voz ouvida (played, só WhatsApp)
	Falhou   Status = "falhou"
)

// Avanco agrupa o que identifica a mensagem e o status novo, para a query decidir se avança.
type Avanco struct {
	TenantID   pgtype.UUID
	Canal      string
	IDExterno  string
	Status     Status
	ErroCodigo int32 // 0 quando não houve erro
}

// AvancarStatus só avança, e falhou é final: devolve false quando nada mudou.
func AvancarStatus(ctx context.Context, tx pgx.Tx, a Avanco) (bool, error) {
	q := db.New(tx)
	mudadas, err := q.AvancarStatus(ctx, db.AvancarStatusParams{
		Status:     string(a.Status),
		ErroCodigo: pgtype.Int4{Int32: a.ErroCodigo, Valid: a.ErroCodigo != 0},
		TenantID:   a.TenantID,
		Canal:      a.Canal,
		IDExterno:  a.IDExterno,
	})
	if err != nil {
		return false, fmt.Errorf("avançar status: %w", err)
	}
	ref := Ref{TenantID: a.TenantID, Canal: a.Canal, IDExterno: a.IDExterno}
	if err := avisarSeMudou(ctx, q, ref, mudadas); err != nil {
		return false, err
	}
	return mudadas > 0, nil
}
