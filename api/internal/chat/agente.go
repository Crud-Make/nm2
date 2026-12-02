package chat

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// Conversa da pessoa com o agente da equipe (spec 057): uma por pessoa, só ela participa, texto ou áudio gravado (spec 063).
const (
	tipoAgente = "agente"
	nomeAgente = "Agente da equipe"
)

// EventoPerguntaAoAgente é publicado na conversa do tipo agente (spec 057).
var EventoPerguntaAoAgente = eventos.Declarar("chat.pergunta_ao_agente.v1")

// errSoTexto é a recusa do arquivo na conversa com o agente; áudio gravado entra (spec 063).
var errSoTexto = &ErrRegra{"A conversa com o agente aceita só texto e áudio gravado"}

// tipoDe devolve o tipo da conversa do tenant; de outro tenant ou inexistente, ErrNaoEncontrada.
func tipoDe(ctx context.Context, b Banco, tenant, conversa pgtype.UUID) (string, error) {
	tipo, err := db.New(b).TipoDaConversa(ctx, db.TipoDaConversaParams{TenantID: tenant, ID: conversa})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNaoEncontrada
	}
	if err != nil {
		return "", fmt.Errorf("tipo da conversa: %w", err)
	}
	return tipo, nil
}

// recusarNoAgente recusa com 422 a ação que não cabe na conversa com o agente (participantes, sair, arquivar, capa).
func recusarNoAgente(ctx context.Context, b Banco, tenant, conversa pgtype.UUID, titulo string) error {
	tipo, err := tipoDe(ctx, b, tenant, conversa)
	if err != nil {
		return err
	}
	if tipo == tipoAgente {
		return &ErrRegra{titulo}
	}
	return nil
}

// soNoAgente devolve ErrNaoEncontrada para conversa que não é do tipo agente no tenant.
func soNoAgente(ctx context.Context, b Banco, tenant, conversa pgtype.UUID) error {
	tipo, err := tipoDe(ctx, b, tenant, conversa)
	if err != nil {
		return err
	}
	if tipo != tipoAgente {
		return ErrNaoEncontrada
	}
	return nil
}
