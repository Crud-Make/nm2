package calculo

import (
	"errors"
	"fmt"
	"strings"
)

// ErroDeCampo é a entrada inválida que volta 422 com o campo.
type ErroDeCampo struct {
	Campo  string
	Motivo string
}

func (e *ErroDeCampo) Error() string { return e.Campo + ": " + e.Motivo }

// Faltando são os meses (AAAA-MM) sem valor de uma série.
type Faltando struct {
	Indice string   `json:"indice"`
	Meses  []string `json:"meses"`
}

// ErroDeIndices é o 422 de mês sem índice: nada é contado como 0% (spec 035, item 5).
type ErroDeIndices struct {
	Faltando []Faltando
}

func (e *ErroDeIndices) Error() string {
	partes := make([]string, 0, len(e.Faltando))
	for _, f := range e.Faltando {
		partes = append(partes, fmt.Sprintf("%s %s", f.Indice, strings.Join(f.Meses, ",")))
	}
	return "índices faltando: " + strings.Join(partes, "; ")
}

// ErrSemIndices é a tabela ainda vazia: a primeira importação não rodou (503).
var ErrSemIndices = errors.New("índices ainda não importados")
