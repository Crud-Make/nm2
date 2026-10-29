package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// EditarCadastro muda nome, do que trata e exemplos de um criado ativo (cenário 1); vale na próxima escolha.
func (m *Modulo) EditarCadastro(ctx context.Context, tenant pgtype.UUID, chave string, c Cadastro) (Agente, error) {
	c, err := c.validado()
	if err != nil {
		return Agente{}, err
	}
	var id pgtype.UUID
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		k, err := criadoParaEscrever(ctx, tx, tenant, chave)
		if err != nil {
			return err
		}
		id, err = db.New(tx).EditarCadastro(ctx, db.EditarCadastroParams{TenantID: tenant, ID: k.ID, Nome: pgtype.Text{String: c.Nome, Valid: true},
			Assunto: pgtype.Text{String: c.Assunto, Valid: true}, Exemplos: c.Exemplos})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAgenteNaoExiste
		}
		if err != nil {
			return fmt.Errorf("editar cadastro: %w", nomeEmUso(err))
		}
		return nil
	})
	if err != nil {
		return Agente{}, err
	}
	return m.Ler(ctx, tenant, id)
}

// criadoParaEscrever é a chave das rotas só do criado (cadastro, duplicar, arquivar, números): papel do sistema é 400.
func criadoParaEscrever(ctx context.Context, d DBTX, tenant pgtype.UUID, chave string) (Chave, error) {
	if conferirPapel(chave) == nil {
		return Chave{}, ErrPapelInvalido
	}
	return chaveParaEscrever(ctx, d, tenant, chave)
}
