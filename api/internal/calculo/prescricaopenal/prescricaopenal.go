// Package prescricaopenal é o motor criminal_prescricao: prazos e status das prescrições penais (spec 094, criminal.md §5).
package prescricaopenal

import (
	"context"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Identificação do tipo no catálogo (spec 094, cenário 2).
const (
	tipoCalculo  = "criminal_prescricao"
	versaoRegras = "2026-12-20"
)

type calculadora struct{}

// Novo devolve o motor criminal_prescricao.
func Novo() motor.Motor { return calculadora{} }

// Tipo devolve o item do catálogo com o formulário; observações é sempre o último grupo.
func (calculadora) Tipo() motor.TipoDeCalculo {
	return motor.TipoDeCalculo{Tipo: tipoCalculo, Nome: "Prescrição penal", Area: "criminal",
		VersaoRegras: versaoRegras, Situacao: "pronto",
		Grupos: []motor.Grupo{grupoProcesso(), grupoParametros(), grupoMarcos(), grupoSuspensoes(), grupoObservacoes()}}
}

// Calcular valida o formulário e conta cada espécie de prescrição entre os marcos; não lê índices.
func (calculadora) Calcular(_ context.Context, e motor.Entrada, _ motor.Leitor) (motor.Resultado, error) {
	f, err := lerFormulario(e.Formulario)
	if err != nil {
		return motor.Resultado{}, err
	}
	p, err := validar(f, e.Hoje)
	if err != nil {
		return motor.Resultado{}, err
	}
	return planilha{p: p, especies: calcularEspecies(p)}.resultado(), nil
}
