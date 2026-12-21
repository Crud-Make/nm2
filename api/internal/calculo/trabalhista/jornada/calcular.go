package jornada

import (
	"fmt"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Calcular devolve as parcelas mês a mês, os reflexos e o FGTS, com os critérios adotados.
// Entrada impossível volta como *motor.ErroDeCampo; salário mínimo faltando, como *motor.ErroDeIndices.
func Calcular(c verba.Contrato, e Entrada) ([]verba.Parcela, []motor.Criterio, error) {
	p, err := novoPedido(c, e)
	if err != nil {
		return nil, nil, fmt.Errorf("jornada: %w", err)
	}
	p.criteriosFixos()
	var ps []verba.Parcela
	for _, ma := range p.meses {
		ps = append(ps, p.mensais(ma)...)
	}
	ps = append(ps, p.reflexoDecimo()...)
	ps = append(ps, p.reflexoFerias()...)
	ps = append(ps, p.reflexoAviso()...)
	return append(ps, p.fgts(ps)...), p.criterios, nil
}
