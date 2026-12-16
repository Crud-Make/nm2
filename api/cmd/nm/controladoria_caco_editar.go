package main

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// EditarCampo liga as ferramentas de correção do Caco (spec 085) ao módulo, numa transação com o registro em caco_acoes.
func (p portaControladoria) EditarCampo(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, cnj, campo, valor string, fonteCerta bool) (string, error) {
	r := "igual"
	err := pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		e, err := agente.CacoEditar(ctx, tx, quem.TenantID, cliente, cnj, campo, valor, fonteCerta)
		switch {
		case e.Pendencia.Valid:
			r = "divergencia"
		case e.Historico.Valid:
			r = "editado"
		}
		return err
	})
	return r, err
}
