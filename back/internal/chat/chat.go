// Package chat é dono do chat interno da equipe: conversas, participantes e mensagens (spec 041).
package chat

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Banco é o pool ou a transação em que o caso de uso roda.
type Banco = db.DBTX

// Transacional é o pool: o caso de uso que grava e avisa abre a transação dele.
type Transacional interface {
	db.DBTX
	eventos.Iniciador
}

// Nomes resolve o nome dos usuários do tenant (porta do módulo usuario); id de outro tenant não volta.
type Nomes func(ctx context.Context, tenantID pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)

// Tipos de aviso no SSE (decisão 016); nenhum leva texto nem nome.
const (
	avisoMensagem = "chat.mensagem"
	avisoConversa = "chat.conversa"
)

// ErrNaoEncontrada vira 404: a conversa não existe, é de outro escritório ou quem pediu não participa.
var ErrNaoEncontrada = errors.New("conversa não encontrada")

// ErrVinculo é a pessoa, o cliente ou o processo do corpo fora do escritório; vira 404 com o título.
type ErrVinculo struct{ Titulo string }

func (e *ErrVinculo) Error() string { return "vínculo fora do escritório: " + e.Titulo }

// ErrRegra é o dado que fere uma regra da spec; vira 422 com o título.
type ErrRegra struct{ Titulo string }

func (e *ErrRegra) Error() string { return "regra do chat: " + e.Titulo }

// conferirParticipacao devolve ErrNaoEncontrada para quem não está na conversa, inclusive de outro tenant.
func conferirParticipacao(ctx context.Context, b Banco, tenant, conversa, usuario pgtype.UUID) error {
	ok, err := db.New(b).SouParticipante(ctx, db.SouParticipanteParams{TenantID: tenant, ConversaID: conversa, UsuarioID: usuario})
	if err != nil {
		return fmt.Errorf("conferir participação: %w", err)
	}
	if !ok {
		return ErrNaoEncontrada
	}
	return nil
}

// conferirUsuarios confere que todos os ids são da equipe do tenant e devolve os nomes.
func conferirUsuarios(ctx context.Context, nomes Nomes, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
	achados, err := nomes(ctx, tenant, ids)
	if err != nil {
		return nil, fmt.Errorf("nomes da equipe: %w", err)
	}
	for _, id := range ids {
		if _, ok := achados[id]; !ok {
			return nil, &ErrVinculo{"Pessoa da equipe não encontrada"}
		}
	}
	return achados, nil
}

func instante(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func idOuVazio(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return id.String()
}
