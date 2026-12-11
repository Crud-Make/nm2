package listas

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

// Ativa diz se a chave é opção ligada da lista do tenant; é como os outros módulos validam o que gravam.
func Ativa(ctx context.Context, b Banco, tenant pgtype.UUID, tipo, chave string) (bool, error) {
	l, err := Listar(ctx, b, tenant, tipo)
	for _, o := range l {
		if o.Chave == chave {
			return o.Ativa, nil
		}
	}
	return false, err
}
