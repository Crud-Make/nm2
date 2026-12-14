package listas

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// Ajuste é o schema AjusteDeOpcao: troca o rótulo, liga ou desliga; campo ausente fica como está.
type Ajuste struct {
	Rotulo *string `json:"rotulo,omitempty"`
	Ativa  *bool   `json:"ativa,omitempty"`
}

// Ajustar renomeia, liga ou desliga uma opção do tenant. Desligar só a tira das telas; nada é apagado.
func Ajustar(ctx context.Context, b Banco, tenant, id pgtype.UUID, a Ajuste) (Opcao, error) {
	if a.Rotulo != nil {
		r := strings.TrimSpace(*a.Rotulo)
		if !rotuloValido(r) {
			return Opcao{}, ErrInvalido
		}
		a.Rotulo = &r
	}
	if a.Rotulo == nil && a.Ativa == nil {
		return Opcao{}, ErrInvalido
	}
	o, err := ler(b.QueryRow(ctx, `UPDATE listas_opcoes SET rotulo = coalesce($3, rotulo), ativa = coalesce($4, ativa)
		WHERE tenant_id = $1 AND id = $2 RETURNING `+colunas, tenant, id, a.Rotulo, a.Ativa))
	if err != nil {
		return o, fmt.Errorf("ajustar opção: %w", err)
	}
	return o, nil
}
