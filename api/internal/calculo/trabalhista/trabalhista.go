// Package trabalhista é o motor trabalhista_rescisao_e_verbas da spec 094: lê o formulário, chama as peças e monta a planilha.
package trabalhista

import (
	"context"
	"fmt"
	"maps"
	"math/big"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/jornada"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/liquidacao"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/rescisao"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Identificação do tipo no catálogo (spec 094, cenário 2); sem gabarito do PJe-Calc, sai em conferência (cenário 29).
const (
	tipoCalculo    = "trabalhista_rescisao_e_verbas"
	versaoRegras   = "2026-12-20"
	situacaoDoTipo = "em_conferencia"
)

type calculadora struct{}

// Novo devolve o motor trabalhista_rescisao_e_verbas.
func Novo() motor.Motor { return calculadora{} }

// Tipo devolve o item do catálogo com o formulário; observações é sempre o último grupo.
func (calculadora) Tipo() motor.TipoDeCalculo {
	return motor.TipoDeCalculo{Tipo: tipoCalculo, Nome: "Rescisão e verbas trabalhistas", Area: "trabalhista",
		VersaoRegras: versaoRegras, Situacao: situacaoDoTipo,
		Grupos: []motor.Grupo{grupoProcesso(), grupoContrato(), grupoPedidos(), grupoLiquidacao(), grupoObservacoes()}}
}

// Calcular valida o formulário, calcula as verbas rescisórias e as de jornada e liquida tudo até a data do cálculo.
func (calculadora) Calcular(ctx context.Context, e motor.Entrada, l motor.Leitor) (motor.Resultado, error) {
	f, err := lerFormulario(e.Formulario)
	if err != nil {
		return motor.Resultado{}, err
	}
	if err := conferirTamanhos(f); err != nil {
		return motor.Resultado{}, err
	}
	p, err := validar(f, e.Hoje)
	if err != nil {
		return motor.Resultado{}, err
	}
	ps, criterios, err := p.parcelas(ctx, l)
	if err != nil {
		return motor.Resultado{}, err
	}
	liq, err := liquidacao.Liquidar(ctx, l, contratoDaLiquidacao(p.contrato), ps, p.opcoes)
	if err != nil {
		return motor.Resultado{}, fmt.Errorf("liquidar: %w", traduzir(err, nil))
	}
	return conta{p: p, ps: ps, liq: liq, criterios: criterios}.resultado(), nil
}

// parcelas chama a rescisão e, se houver pedido de jornada, a jornada; os critérios das duas vão juntos.
func (p *pedido) parcelas(ctx context.Context, l motor.Leitor) ([]verba.Parcela, []motor.Criterio, error) {
	ps, criterios, err := rescisao.Calcular(p.contrato, p.rescisao)
	if err != nil {
		return nil, nil, fmt.Errorf("verbas rescisórias: %w", traduzir(err, deRescisao))
	}
	if !p.temJornada {
		return ps, criterios, nil
	}
	if i := p.jornada.Insalubridade; i != nil && i.Base == jornada.BaseSalarioMinimo {
		if p.jornada.SalarioMinimo, err = salarioMinimo(ctx, l, p.contrato); err != nil {
			return nil, nil, err
		}
	}
	pj, cj, err := jornada.Calcular(p.contrato, p.jornada)
	if err != nil {
		return nil, nil, fmt.Errorf("jornada: %w", traduzir(err, p.deJornada()))
	}
	return append(ps, pj...), append(criterios, cj...), nil
}

// salarioMinimo lê a série do contrato inteiro (com a projeção do aviso); mês ausente a jornada recusa.
func salarioMinimo(ctx context.Context, l motor.Leitor, c verba.Contrato) (map[string]*big.Rat, error) {
	ate := c.Dispensa.AddDate(0, 0, c.DiasDeAviso)
	sm, err := l.Serie(ctx, motor.SerieSalarioMinimo, mesDe(c.Admissao), mesDe(ate))
	if err != nil {
		return nil, fmt.Errorf("ler salário mínimo: %w", err)
	}
	return sm, nil
}

// contratoDaLiquidacao zera o salário já pago do mês da dispensa: o saldo de salário vem como parcela deferida e
// entraria duas vezes na base do INSS. Apagar a chave não basta, porque o mês sem valor usa o anterior.
func contratoDaLiquidacao(c verba.Contrato) verba.Contrato {
	c.Salarios = maps.Clone(c.Salarios)
	c.Salarios[mesDe(c.Dispensa)] = new(big.Rat)
	return c
}
