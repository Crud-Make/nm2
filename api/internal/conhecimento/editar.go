package conhecimento

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// Editar troca nome ou texto e põe o job; texto igual não gasta chave, porque o job compara o hash (cenário 8).
func (s *Servico) Editar(ctx context.Context, tenant, id pgtype.UUID, nome, texto *string) (Fonte, error) {
	var f db.FontesConhecimento
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		atual, err := lerFonte(ctx, tx, tenant, id)
		if err != nil {
			return err
		}
		if atual.Estado == estadoArquivada {
			return ErrNaoEncontrada
		}
		p := db.EditarFonteParams{TenantID: tenant, ID: id, Nome: atual.Nome, Texto: atual.Texto,
			HashConteudo: atual.HashConteudo, NomeArquivo: atual.NomeArquivo}
		if nome != nil {
			p.Nome = *nome
		}
		if texto != nil {
			if atual.NomeArquivo.Valid {
				return errTextoArquivo
			}
			if atual.Tipo == tipoFAQ && len(dividirFAQ(*texto)) == 0 {
				return errFAQVazio
			}
			p.Texto, p.HashConteudo = *texto, hashDe([]byte(*texto))
		}
		f, err = db.New(tx).EditarFonte(ctx, p)
		if violouUnico(err) {
			return errNomeRepetido
		}
		if err != nil {
			return fmt.Errorf("editar fonte: %w", err)
		}
		return s.enfileirar(ctx, tx, tenant, id)
	})
	if err != nil {
		return Fonte{}, err
	}
	return deFonte(f), nil
}

// lerFonte devolve ErrNaoEncontrada para id inexistente ou de outro tenant (404, nunca 403).
func lerFonte(ctx context.Context, d db.DBTX, tenant, id pgtype.UUID) (db.LerFonteRow, error) {
	f, err := db.New(d).LerFonte(ctx, db.LerFonteParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return f, ErrNaoEncontrada
	}
	if err != nil {
		return f, fmt.Errorf("ler fonte: %w", err)
	}
	return f, nil
}
