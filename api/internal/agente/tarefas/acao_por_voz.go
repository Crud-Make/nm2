package tarefas

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// RegistrarPorVoz grava em Ações do Caco, na transação de quem chama, a ação que nome pediu e aceitou falando com o Caco
// (spec 113, item 6). tipo, criado e cliente são os que o Desfazer da ação usa.
func RegistrarPorVoz(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, tipo, alvo, resumo, nome string, criado, cliente pgtype.UUID) error {
	return registrarNoCaco(ctx, tx, tenant, tipo, alvo, resumo+"; pedido e aceito por "+nome+", por voz", criado, cliente, pgtype.UUID{})
}
