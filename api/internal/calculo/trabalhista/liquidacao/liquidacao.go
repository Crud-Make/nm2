// Package liquidacao faz a liquidação trabalhista: prescrição, correção, juros, INSS, IRRF e honorários (spec 094, etapa 4).
package liquidacao

import (
	"context"
	"errors"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Liquidar atualiza as parcelas até c.DataCalculo e desconta INSS e IRRF; mês sem índice devolve *motor.ErroDeIndices
// e opção inválida *motor.ErroDeCampo.
func Liquidar(ctx context.Context, l motor.Leitor, c verba.Contrato, ps []verba.Parcela, o Opcoes) (Resultado, error) {
	return Resultado{}, errors.New("liquidacao: em construção")
}
