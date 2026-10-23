// Package conversa guarda as conversas e as mensagens de cada escritório.
package conversa

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

const janelaDeAtendimento = 24 * time.Hour

// Mensagem é o que um canal entrega à conversa, de entrada ou de saída.
type Mensagem struct {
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
func RegistrarRecebida(ctx context.Context, tx pgx.Tx, m Mensagem) error {
	q := db.New(tx)
	conversaID, nova, err := inserir(ctx, q, m, "entrada", "recebida")
	if err != nil || !nova {
		return err
	}
	em := pgtype.Timestamptz{Time: m.EnviadaEm, Valid: true}
	err = q.AtualizarPorRecebida(ctx, db.AtualizarPorRecebidaParams{
		EnviadaEm: em, Previa: m.Previa, TenantID: m.TenantID, ID: conversaID,
		JanelaAbertaAte: pgtype.Timestamptz{Time: m.EnviadaEm.Add(janelaDeAtendimento), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("atualizar conversa: %w", err)
	}
	return avisar(ctx, q, m.ref(), AvisoMensagemNova)
}

// inserir garante a conversa e grava a mensagem; nova é false quando o id externo já existia.
func inserir(ctx context.Context, q *db.Queries, m Mensagem, direcao, status string) (conversaID pgtype.UUID, nova bool, err error) {
	em := pgtype.Timestamptz{Time: m.EnviadaEm, Valid: true}
	conversaID, err = q.GarantirConversa(ctx, db.GarantirConversaParams{
		TenantID: m.TenantID, ContatoID: m.ContatoID, Canal: m.Canal, UltimaMensagemEm: em,
	})
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("garantir conversa: %w", err)
	}
	_, err = q.InserirMensagem(ctx, db.InserirMensagemParams{
		TenantID: m.TenantID, ConversaID: conversaID, Canal: m.Canal, IDExterno: m.IDExterno,
		Direcao: direcao, Tipo: m.Tipo, Conteudo: m.Conteudo, Status: status, EnviadaEm: em,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return conversaID, false, nil
	}
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("inserir mensagem: %w", err)
	}
	return conversaID, true, nil
}

func (m Mensagem) ref() Ref {
	return Ref{TenantID: m.TenantID, Canal: m.Canal, IDExterno: m.IDExterno}
}

// Previa é o texto da lista de conversas: o começo da mensagem, ou o tipo entre colchetes.
func Previa(tipo, texto string) string {
	if tipo != "text" {
		return "[" + tipo + "]"
	}
	const tamanho = 100
	if utf8.RuneCountInString(texto) <= tamanho {
		return texto
	}
	return string([]rune(texto)[:tamanho]) + "…"
}
