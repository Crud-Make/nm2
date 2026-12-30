package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// Editar troca só os campos enviados, numa instrução, e põe o job; texto igual não gasta chave, porque o job compara
// o hash (cenário 8). Tipo e origem (arquivo ou texto colado) não mudam, então a conferência antes não corre risco.
func (s *Servico) Editar(ctx context.Context, tenant, id pgtype.UUID, nome, texto *string) (Fonte, error) {
	p := db.EditarFonteParams{TenantID: tenant, ID: id, Nome: opcional(nome)}
	if texto != nil {
		p.Texto, p.HashConteudo = opcional(texto), pgtype.Text{String: hashDe([]byte(*texto)), Valid: true}
	}
	var f db.FontesConhecimento
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		atual, err := lerFonte(ctx, tx, tenant, id)
		if err != nil {
			return err
		}
		if err := conferirEdicao(atual, texto); err != nil {
			return err
		}
		f, err = db.New(tx).EditarFonte(ctx, p)
		if violouUnico(err) {
			return errNomeRepetido
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada // arquivada no meio
		}
		if err != nil {
			return fmt.Errorf("editar fonte: %w", err)
		}
		return s.enfileirar(ctx, tx, tenant, id)
	})
	if err == nil && f.Nome == FonteCorrecoes {
		err = acertarComATela(ctx, s, tenant)
	}
	if err != nil {
		return Fonte{}, err
	}
	return deFonte(f), nil
}

func conferirEdicao(atual db.LerFonteRow, texto *string) error {
	switch {
	case atual.Estado == estadoArquivada:
		return ErrNaoEncontrada
	case importada(atual.Nome, atual.ClienteID):
		return errImportada
	case texto == nil:
		return nil
	case atual.NomeArquivo.Valid:
		return errTextoArquivo
	case atual.Tipo == tipoFAQ && len(dividirFAQ(*texto)) == 0:
		return errFAQVazio
	}
	return nil
}

func opcional(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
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

// importada: veio do Drive, do ClickUp ou foi ligada a uma pasta; o texto original não muda pela tela.
func importada(nome string, cliente pgtype.UUID) bool {
	return cliente.Valid || strings.HasPrefix(nome, "Drive · ") || strings.HasPrefix(nome, "ClickUp · ")
}
