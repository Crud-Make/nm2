// Package execucao é o motor criminal_execucao da spec 094: progressões, livramento, saída temporária e término.
package execucao

import (
	"context"
	"strconv"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Identificação do tipo no catálogo (spec 094, cenário 2).
const (
	tipoCalculo  = "criminal_execucao"
	versaoRegras = "2026-12-20"
)

// situacaoDoTipo: o método de dias do SEEU não foi conferido na fonte (cenário 30), então o tipo sai em conferência.
const situacaoDoTipo = "em_conferencia"

type calculadora struct{}

// Novo devolve o motor criminal_execucao.
func Novo() motor.Motor { return calculadora{} }

// Tipo devolve o item do catálogo com o formulário; observações é sempre o último grupo.
func (calculadora) Tipo() motor.TipoDeCalculo {
	return motor.TipoDeCalculo{Tipo: tipoCalculo, Nome: "Execução penal: progressões, livramento e término",
		Area: "criminal", VersaoRegras: versaoRegras, Situacao: situacaoDoTipo,
		Grupos: []motor.Grupo{grupoProcesso(), grupoCondenacoes(), grupoExecucao(), grupoLancamentos(),
			grupoCriterios(), grupoObservacoes()}}
}

// Calcular valida o formulário, escolhe a lei mais benéfica de cada condenação e conta as datas nos dois modos.
// Não lê índices: o Leitor fica sem uso.
func (calculadora) Calcular(_ context.Context, e motor.Entrada, _ motor.Leitor) (motor.Resultado, error) {
	f, err := lerFormulario(e.Formulario)
	if err != nil {
		return motor.Resultado{}, err
	}
	p, err := validar(f, e.Hoje)
	if err != nil {
		return motor.Resultado{}, err
	}
	cred, err := contarCreditos(p)
	if err != nil {
		return motor.Resultado{}, err
	}
	esc := make([]escolha, len(p.condenacoes))
	for i, c := range p.condenacoes {
		esc[i] = maisBenefica(c, p.hoje)
	}
	outro := modoDias
	if p.modo == modoDias {
		outro = modoCalendario
	}
	return montar(contar(p, p.modo, esc, cred), contar(p, outro, esc, cred)), nil
}

func itoa(n int) string { return strconv.Itoa(n) }
