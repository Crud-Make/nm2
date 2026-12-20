package main

// PROVISÓRIO até a integração com calculo/planilha

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// geradorProvisorio responde PDF indisponível para todo formato (503) até o calculo/planilha entrar na integração.
type geradorProvisorio struct{}

func (geradorProvisorio) Gerar(context.Context, pgtype.UUID, string, motor.Calculo) ([]byte, string, error) {
	return nil, "", motor.ErrPDFIndisponivel
}
