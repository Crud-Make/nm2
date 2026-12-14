package controladoria

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/listas"
)

// ErrTipoDocumento vira 422: o tipo do anexo não é opção ligada da lista tipo_documento do escritório (spec 074).
var ErrTipoDocumento = errors.New("tipo de documento inválido")

const tituloTipoDocumento = "Tipo de documento inválido"

// tipoDocumentoAtivo aceita o vazio (nome livre) e a chave ligada da lista do tenant.
func tipoDocumentoAtivo(ctx context.Context, b Banco, tenant pgtype.UUID, tipo string) error {
	if tipo == "" {
		return nil
	}
	if len(tipo) > 60 {
		return ErrTipoDocumento
	}
	ok, err := listas.Ativa(ctx, b, tenant, "tipo_documento", tipo)
	if err != nil {
		return fmt.Errorf("ler tipos de documento: %w", err)
	}
	if !ok {
		return ErrTipoDocumento
	}
	return nil
}
