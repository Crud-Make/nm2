package jornada

import (
	"errors"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Calcular devolve as parcelas mês a mês, os reflexos e o FGTS, com os critérios adotados.
// Entrada impossível volta como *motor.ErroDeCampo; salário mínimo faltando, como *motor.ErroDeIndices.
func Calcular(c verba.Contrato, e Entrada) ([]verba.Parcela, []motor.Criterio, error) {
	return nil, nil, errors.New("jornada: em construção")
}
