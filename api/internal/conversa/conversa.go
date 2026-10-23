// Package conversa guarda as conversas e as mensagens de cada escritório.
package conversa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

const janelaDeAtendimento = 24 * time.Hour

type Recebida struct {
	TenantID  pgtype.UUID
	ContatoID pgtype.UUID
	Canal     string
	IDExterno string
	Tipo      string
	Previa    string
	Conteudo  []byte
	EnviadaEm time.Time
}

// RegistrarRecebida é idempotente pelo id externo: reentrega e corrida não duplicam nem contam duas vezes.
func RegistrarRecebida(ctx context.Context, tx pgx.Tx, m Recebida) error {
	q := db.New(tx)
	em := pgtype.Timestamptz{Time: m.EnviadaEm, Valid: true}
	conversaID, err := q.GarantirConversa(ctx, db.GarantirConversaParams{
		TenantID: m.TenantID, ContatoID: m.ContatoID, Canal: m.Canal, UltimaMensagemEm: em,
	})
	if err != nil {
		return fmt.Errorf("garantir conversa: %w", err)
	}
	inseridas, err := q.InserirMensagem(ctx, db.InserirMensagemParams{
		TenantID: m.TenantID, ConversaID: conversaID, Canal: m.Canal, IDExterno: m.IDExterno,
		Direcao: "entrada", Tipo: m.Tipo, Conteudo: m.Conteudo, Status: "recebida", EnviadaEm: em,
	})
	if err != nil {
		return fmt.Errorf("inserir mensagem: %w", err)
	}
	if inseridas == 0 {
		return nil
	}
	err = q.AtualizarPorRecebida(ctx, db.AtualizarPorRecebidaParams{
		EnviadaEm: em, Previa: m.Previa, TenantID: m.TenantID, ID: conversaID,
		JanelaAbertaAte: pgtype.Timestamptz{Time: m.EnviadaEm.Add(janelaDeAtendimento), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("atualizar conversa: %w", err)
	}
	return nil
}
