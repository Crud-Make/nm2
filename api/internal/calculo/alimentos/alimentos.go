// Package alimentos é o motor alimentos_atrasados da spec 094: prestações, prescrição, imputação e ritos.
package alimentos

import (
	"context"
	"fmt"
	"math/big"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Identificação do tipo no catálogo (spec 094, cenário 2).
const (
	tipoCalculo  = "alimentos_atrasados"
	versaoRegras = "2026-12-20"
)

type calculadora struct{}

// Novo devolve o motor alimentos_atrasados.
func Novo() motor.Motor { return calculadora{} }

// Tipo devolve o item do catálogo com o formulário; observações é sempre o último grupo.
func (calculadora) Tipo() motor.TipoDeCalculo {
	return motor.TipoDeCalculo{Tipo: tipoCalculo, Nome: "Pensão alimentícia em atraso", Area: "familia",
		VersaoRegras: versaoRegras, Situacao: situacaoDoTipo,
		Grupos: []motor.Grupo{grupoProcesso(), grupoParametros(), grupoLancamentos(), grupoExecucao(),
			grupoCriterios(), grupoObservacoes()}}
}

// Calcular valida o formulário, gera as prestações, imputa os pagamentos, atualiza os saldos e separa os ritos.
func (calculadora) Calcular(ctx context.Context, e motor.Entrada, l motor.Leitor) (motor.Resultado, error) {
	f, err := lerFormulario(e.Formulario)
	if err != nil {
		return motor.Resultado{}, err
	}
	p, err := validar(f, e.Hoje)
	if err != nil {
		return motor.Resultado{}, err
	}
	vs := vencimentos(p)
	if len(vs) == 0 {
		return motor.Resultado{}, erro("fim", "nenhum vencimento entre o início e a data final")
	}
	var sm map[string]*big.Rat
	if p.modalidade == percentualSM {
		if sm, err = lerSalarioMinimo(ctx, l, vs); err != nil {
			return motor.Resultado{}, err
		}
	}
	ps, err := cronograma(p, vs, sm)
	if err != nil {
		return motor.Resultado{}, err
	}
	t, err := civel.Carregar(ctx, l, vs[0], p.fim, p.criterios)
	if err != nil {
		return motor.Resultado{}, fmt.Errorf("carregar correção e juros: %w", err)
	}
	c, err := calcular(p, ps, t.Atualizar)
	if err != nil {
		return motor.Resultado{}, err
	}
	return c.resultado(t.Indices(), sm), nil
}

// conta é o cálculo pronto para virar planilha.
type conta struct {
	p     pedido
	ps    []*prestacao
	sobra *big.Rat
}

// calcular faz os passos 2 a 5 de B.5 sobre o cronograma.
func calcular(p pedido, ps []*prestacao, at atualizador) (conta, error) {
	marcarLimites(p, ps)
	sobra, err := imputar(p, ps, at)
	if err != nil {
		return conta{}, err
	}
	marcarPrescritas(p, ps)
	separarRitos(p, ps)
	for _, x := range ps {
		if x.prescrita || !x.emAberto() {
			continue
		}
		if x.final, err = at(x.capital, p.fim); err != nil {
			return conta{}, fmt.Errorf("atualizar %s até %s: %w", x.capital.Descricao, formatar(p.fim), err)
		}
	}
	return conta{p: p, ps: ps, sobra: sobra}, nil
}
