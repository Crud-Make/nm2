package controladoria

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// CriarPastaImportada abre a pasta da tarefa do tipo Cliente do ClickUp com o nome original (spec 096, item 3).
// Não cria com nome de menos de 2 palavras, com homônimo ou quando já há pasta do mesmo nome sem autorização;
// nesses casos devolve cliente vazio e o motivo (sem o nome). Pasta já existente e autorizada volta como está.
func CriarPastaImportada(ctx context.Context, b Transacional, tenant pgtype.UUID, a Autor, nome string) (pgtype.UUID, string, error) {
	nome = strings.TrimSpace(nome)
	if len(strings.Fields(nome)) < 2 {
		return pgtype.UUID{}, "nome com menos de 2 palavras", nil
	}
	// Confere antes do CriarPasta: o homônimo lá vira pendência a cada rodada, e a pasta existente voltaria sem autorização.
	ja, err := pastaExistente(ctx, b, tenant, nome, "")
	if errors.Is(err, ErrPastaHomonima) {
		return pgtype.UUID{}, "2 ou mais clientes com o mesmo nome", nil
	}
	if err != nil {
		return pgtype.UUID{}, "", err
	}
	if ja.Valid {
		ok, err := ClienteAutorizado(ctx, b, tenant, ja)
		if err != nil || !ok {
			return pgtype.UUID{}, "cliente sem autorização de processamento", err
		}
		return ja, "", nil
	}
	id, err := CriarPasta(ctx, b, tenant, a, nome, "")
	if errors.Is(err, ErrPastaHomonima) {
		return pgtype.UUID{}, "2 ou mais clientes com o mesmo nome", nil
	}
	if err != nil {
		return pgtype.UUID{}, "", err
	}
	return id, "", nil
}
