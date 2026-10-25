package conversa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// JaAssumidaError vira 409 na rota: outro atendente assumiu antes; Por diz quem.
type JaAssumidaError struct {
	TenantID pgtype.UUID
	Por      pgtype.UUID
}

func (e *JaAssumidaError) Error() string { return "conversa já assumida por outro atendente" }

// ErrNaoAssumiu vira 409 na rota: só quem assumiu devolve à IA.
var ErrNaoAssumiu = errors.New("conversa não está com este atendente")

// VerConversa traz o cabeçalho da conversa; de outro tenant dá ErrNaoEncontrada.
func VerConversa(ctx context.Context, b Banco, tenantID, conversaID pgtype.UUID) (Resumo, error) {
	l, err := db.New(b).VerConversa(ctx, db.VerConversaParams{TenantID: tenantID, ID: conversaID, Janela: janelaSQL()})
	if errors.Is(err, pgx.ErrNoRows) {
		return Resumo{}, ErrNaoEncontrada
	}
	if err != nil {
		return Resumo{}, fmt.Errorf("ver conversa: %w", err)
	}
	return resumoDe(db.ListarConversasRow(l)), nil
}

// Assumir passa a conversa ao humano por update condicional: de dois atendentes ao mesmo tempo, só um leva.
// Repetir pelo mesmo atendente devolve o mesmo resultado.
func Assumir(ctx context.Context, b Banco, tenantID, conversaID, usuarioID pgtype.UUID) (Resumo, error) {
	_, err := db.New(b).AssumirConversa(ctx, db.AssumirConversaParams{
		TenantID: tenantID, ID: conversaID, UsuarioID: usuarioID,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Resumo{}, fmt.Errorf("assumir conversa: %w", err)
	}
	c, errVer := VerConversa(ctx, b, tenantID, conversaID)
	if errVer != nil || err == nil {
		return c, errVer
	}
	return Resumo{}, &JaAssumidaError{TenantID: tenantID, Por: c.AssumidaPor}
}

// Devolver volta a conversa à IA e limpa quem assumiu e o motivo; só quem assumiu devolve.
func Devolver(ctx context.Context, b Banco, tenantID, conversaID, usuarioID pgtype.UUID) (Resumo, error) {
	_, err := db.New(b).DevolverConversa(ctx, db.DevolverConversaParams{
		TenantID: tenantID, ID: conversaID, UsuarioID: usuarioID,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Resumo{}, fmt.Errorf("devolver conversa: %w", err)
	}
	c, errVer := VerConversa(ctx, b, tenantID, conversaID)
	if errVer != nil || err == nil {
		return c, errVer
	}
	return Resumo{}, ErrNaoAssumiu
}
