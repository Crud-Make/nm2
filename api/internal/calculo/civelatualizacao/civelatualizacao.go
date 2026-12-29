// Package civelatualizacao é o motor civel_atualizacao: atualização de débito judicial cível por parcela (spec 094).
package civelatualizacao

import (
	"context"
	"fmt"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Identificação do tipo no catálogo (spec 094, cenário 2).
const (
	tipoCalculo  = "civel_atualizacao"
	versaoRegras = "2026-12-28"
)

type calculadora struct{}

// Novo devolve o motor civel_atualizacao.
func Novo() motor.Motor { return calculadora{} }

// Tipo devolve o item do catálogo com o formulário; observações é sempre o último grupo.
func (calculadora) Tipo() motor.TipoDeCalculo {
	return motor.TipoDeCalculo{Tipo: tipoCalculo, Nome: "Atualização de débito judicial cível", Area: "civel",
		VersaoRegras: versaoRegras, Situacao: "pronto",
		Grupos: []motor.Grupo{grupoProcesso(), grupoParametros(), grupoLancamentos(), grupoCriterios(), grupoObservacoes()}}
}

// Calcular valida o formulário, atualiza as parcelas abatendo os pagamentos, soma os encargos e devolve a planilha.
func (calculadora) Calcular(ctx context.Context, e motor.Entrada, l motor.Leitor) (motor.Resultado, error) {
	f, err := lerFormulario(e.Formulario)
	if err != nil {
		return motor.Resultado{}, err
	}
	p, err := validar(f, e.Hoje)
	if err != nil {
		return motor.Resultado{}, err
	}
	tab, err := civel.Carregar(ctx, l, inicio(p), p.final, p.criterios)
	if err != nil {
		return motor.Resultado{}, fmt.Errorf("carregar índices: %w", err)
	}
	c := novaConta(p, tab)
	for _, pg := range p.pagamentos {
		if err := c.pagar(pg); err != nil {
			return motor.Resultado{}, err
		}
	}
	subtotal, err := c.fechar(p.final)
	if err != nil {
		return motor.Resultado{}, fmt.Errorf("atualizar parcelas: %w", err)
	}
	enc, err := calcularEncargos(p, tab, subtotal, c.abatidos)
	if err != nil {
		return motor.Resultado{}, err
	}
	return planilha{p: p, c: c, e: enc, subtotal: subtotal, tab: tab}.resultado(), nil
}

// inicio é a data mais antiga que a conta usa: termos das parcelas, custas e valor da causa.
func inicio(p pedido) time.Time {
	d := p.final
	for _, x := range p.parcelas {
		d = antes(antes(d, x.inicioCorrecao), x.inicioJuros)
	}
	for _, cu := range p.custas {
		d = antes(d, cu.data)
	}
	if p.causa != nil {
		d = antes(d, p.causa.data)
	}
	return d
}

func antes(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}
