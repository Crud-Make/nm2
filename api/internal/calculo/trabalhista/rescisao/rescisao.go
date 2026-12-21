// Package rescisao calcula as verbas rescisórias do cálculo trabalhista (spec 094, trabalhista.md §2).
package rescisao

import (
	"errors"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Calcular devolve as parcelas rescisórias do contrato, com os critérios adotados; entrada inválida volta como
// *motor.ErroDeCampo.
func Calcular(c verba.Contrato, e Entrada) ([]verba.Parcela, []motor.Criterio, error) {
	return nil, nil, errors.New("rescisao: em construção")
}
