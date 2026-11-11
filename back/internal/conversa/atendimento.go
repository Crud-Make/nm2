package conversa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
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
// Repetir pelo mesmo atendente devolve o mesmo resultado. Assumir fecha o aviso da Central na mesma transação.
func Assumir(ctx context.Context, b Transacional, tenantID, conversaID, usuarioID pgtype.UUID) (Resumo, error) {
	return mudarAtendimento(ctx, b, tenantID, conversaID, func(q *db.Queries) error {
		_, err := q.AssumirConversa(ctx, db.AssumirConversaParams{TenantID: tenantID, ID: conversaID, UsuarioID: usuarioID})
		return err
	}, func(c Resumo) error { return &JaAssumidaError{TenantID: tenantID, Por: c.AssumidaPor} })
}

// Devolver volta a conversa à IA e limpa quem assumiu e o motivo; só quem assumiu devolve.
func Devolver(ctx context.Context, b Transacional, tenantID, conversaID, usuarioID pgtype.UUID) (Resumo, error) {
	return mudarAtendimento(ctx, b, tenantID, conversaID, func(q *db.Queries) error {
		_, err := q.DevolverConversa(ctx, db.DevolverConversaParams{TenantID: tenantID, ID: conversaID, UsuarioID: usuarioID})
		return err
	}, func(Resumo) error { return ErrNaoAssumiu })
}

// mudarAtendimento roda o update; sem linha, recusado diz o porquê. Mudou: resolve o aviso e devolve o cabeçalho.
func mudarAtendimento(ctx context.Context, b Transacional, tenantID, conversaID pgtype.UUID,
	mudar func(*db.Queries) error, recusado func(Resumo) error,
) (Resumo, error) {
	var c Resumo
	err := pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		errMudar := mudar(db.New(tx))
		if errMudar != nil && !errors.Is(errMudar, pgx.ErrNoRows) {
			return fmt.Errorf("mudar atendimento: %w", errMudar)
		}
		var err error
		if c, err = VerConversa(ctx, tx, tenantID, conversaID); err != nil {
			return err
		}
		if errMudar != nil {
			return recusado(c)
		}
		if err := aviso.Resolver(ctx, tx, tenantID, aviso.ConversaAguardando, conversaID); err != nil {
			return fmt.Errorf("resolver aviso da conversa: %w", err)
		}
		return nil
	})
	if err != nil {
		return Resumo{}, err
	}
	return c, nil
}
